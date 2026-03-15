package tui

import (
	"filerenamer/internal/config"
	"filerenamer/internal/parser"
	"filerenamer/internal/preview"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Mode represents the current UI mode
type Mode int

const (
	ModeBrowse     Mode = iota // browsing files
	ModePrefix                 // selecting prefix with fuzzy search
	ModeCreator                // entering creator name
	ModeTitle                  // editing title
	ModeYear                   // editing year
	ModeResolution             // editing resolution
	ModeConfirm                // confirming rename
)

// FileEntry represents a file in the listing
type FileEntry struct {
	Name     string
	Path     string
	IsDir    bool
	Size     int64
	Meta     parser.FileMeta
	Selected bool // for batch operations
}

// Model is the main bubbletea model
type Model struct {
	// State
	mode       Mode
	dir        string
	files      []FileEntry
	cursor     int
	scroll     int
	maxVisible int

	// Config
	cfg *config.Config

	// Rename form state
	prefixIdx         int
	prefixScroll      int
	creatorInput      textinput.Model
	titleInput        textinput.Model
	yearInput         textinput.Model
	resInput          textinput.Model
	prefixSearchInput textinput.Model
	selectedPrefix    string

	// Preview
	previewInfo    string
	previewFile    string // which file the preview is for
	previewImgPath string // path to the image being displayed (thumbnail or direct)
	ueberzug       *preview.UeberzugLayer

	// Terminal size
	width  int
	height int

	// Status and errors
	statusMsg string
	errMsg    string

	// Rename history for undo
	history []RenameAction

	// Quit flag
	quitting bool
}

// RenameAction stores a rename operation for undo
type RenameAction struct {
	OldPath string
	NewPath string
}

// Init implements tea.Model
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		textinput.Blink,
		tea.EnterAltScreen,
	)
}

// New creates a new Model
func New(dir string) Model {
	cfg := config.Load()

	creatorInput := textinput.New()
	creatorInput.Placeholder = "Director / Creator name"
	creatorInput.CharLimit = 200

	titleInput := textinput.New()
	titleInput.Placeholder = "Title"
	titleInput.CharLimit = 200

	yearInput := textinput.New()
	yearInput.Placeholder = "Year (e.g. 2022)"
	yearInput.CharLimit = 10

	resInput := textinput.New()
	resInput.Placeholder = "Resolution (e.g. 1080)"
	resInput.CharLimit = 10

	prefixSearchInput := textinput.New()
	prefixSearchInput.Placeholder = "Search or enter custom prefix..."
	prefixSearchInput.CharLimit = 50

	// Start the überzug layer subprocess (nil if not available)
	ueberzug := preview.NewUeberzugLayer()

	m := Model{
		mode:              ModeBrowse,
		dir:               dir,
		cfg:               cfg,
		creatorInput:      creatorInput,
		titleInput:        titleInput,
		yearInput:         yearInput,
		resInput:          resInput,
		prefixSearchInput: prefixSearchInput,
		maxVisible:        20,
		ueberzug:          ueberzug,
	}

	m.loadFiles()
	return m
}

// Cleanup should be called when the program exits to tear down überzug
func (m *Model) Cleanup() {
	if m.ueberzug != nil {
		m.ueberzug.Hide()
		m.ueberzug.Close()
	}
	// Clean up temp thumbnail
	os.Remove(filepath.Join(os.TempDir(), "filerenamer_thumb.png"))
}

func (m *Model) loadFiles() {
	entries, err := os.ReadDir(m.dir)
	if err != nil {
		m.errMsg = fmt.Sprintf("Error reading directory: %v", err)
		return
	}

	m.files = nil
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") {
			continue
		}

		info, err := e.Info()
		if err != nil {
			continue
		}

		fe := FileEntry{
			Name:  e.Name(),
			Path:  filepath.Join(m.dir, e.Name()),
			IsDir: e.IsDir(),
			Size:  info.Size(),
		}

		if !e.IsDir() {
			fe.Meta = parser.Parse(e.Name())
		}

		m.files = append(m.files, fe)
	}

	// Sort: directories first, then alphabetical
	sort.Slice(m.files, func(i, j int) bool {
		if m.files[i].IsDir != m.files[j].IsDir {
			return m.files[i].IsDir
		}
		return strings.ToLower(m.files[i].Name) < strings.ToLower(m.files[j].Name)
	})

	m.cursor = 0
	m.scroll = 0
}

// currentFile returns the currently highlighted file
func (m *Model) currentFile() *FileEntry {
	if len(m.files) == 0 || m.cursor < 0 || m.cursor >= len(m.files) {
		return nil
	}
	return &m.files[m.cursor]
}

// startRename initializes the rename form for the current file
func (m *Model) startRename() {
	f := m.currentFile()
	if f == nil || f.IsDir {
		return
	}

	meta := f.Meta

	m.titleInput.SetValue(meta.CleanTitle)
	m.yearInput.SetValue(meta.Year)
	m.resInput.SetValue(meta.Resolution)
	m.creatorInput.SetValue("")
	m.selectedPrefix = ""
	m.prefixIdx = 0
	m.prefixScroll = 0
	m.prefixSearchInput.SetValue("")
	m.prefixSearchInput.Focus()

	// Hide the image preview while in rename mode
	*m = m.hideImage()

	m.mode = ModePrefix
}

// filteredPrefixes returns prefixes matching the current search query.
// If the query is empty, all prefixes are returned.
func (m Model) filteredPrefixes() []string {
	query := strings.ToLower(m.prefixSearchInput.Value())
	if query == "" {
		return m.cfg.Prefixes
	}
	var out []string
	for _, p := range m.cfg.Prefixes {
		if fuzzyMatch(query, strings.ToLower(p)) {
			out = append(out, p)
		}
	}
	return out
}

// fuzzyMatch returns true if all characters of pattern appear in s in order.
func fuzzyMatch(pattern, s string) bool {
	pi := 0
	for si := 0; si < len(s) && pi < len(pattern); si++ {
		if pattern[pi] == s[si] {
			pi++
		}
	}
	return pi == len(pattern)
}

// executeRename performs the actual file rename
func (m *Model) executeRename() {
	f := m.currentFile()
	if f == nil {
		return
	}

	newName := parser.BuildNewName(
		m.selectedPrefix,
		m.creatorInput.Value(),
		m.titleInput.Value(),
		m.yearInput.Value(),
		m.resInput.Value(),
		f.Meta.Extension,
	)

	if newName == "" || newName == f.Name {
		m.statusMsg = "No changes made"
		m.mode = ModeBrowse
		return
	}

	newPath := filepath.Join(m.dir, newName)

	if _, err := os.Stat(newPath); err == nil {
		m.errMsg = fmt.Sprintf("File already exists: %s", newName)
		return
	}

	if err := os.Rename(f.Path, newPath); err != nil {
		m.errMsg = fmt.Sprintf("Rename failed: %v", err)
		return
	}

	m.history = append(m.history, RenameAction{
		OldPath: f.Path,
		NewPath: newPath,
	})

	m.statusMsg = fmt.Sprintf("Renamed → %s", newName)
	m.mode = ModeBrowse
	m.loadFiles()
}

// undoLast undoes the last rename operation
func (m *Model) undoLast() {
	if len(m.history) == 0 {
		m.statusMsg = "Nothing to undo"
		return
	}

	last := m.history[len(m.history)-1]
	m.history = m.history[:len(m.history)-1]

	if err := os.Rename(last.NewPath, last.OldPath); err != nil {
		m.errMsg = fmt.Sprintf("Undo failed: %v", err)
		return
	}

	m.statusMsg = fmt.Sprintf("Undone: %s", filepath.Base(last.OldPath))
	m.loadFiles()
}

// hideImage tells überzug to remove the current image overlay
func (m Model) hideImage() Model {
	m.previewImgPath = ""
	if m.ueberzug != nil {
		m.ueberzug.Hide()
	}
	return m
}

// showImage tells überzug to display an image in the preview area.
// The coordinates are computed from the right panel position.
func (m Model) showImage(imagePath string) Model {
	m.previewImgPath = imagePath
	if m.ueberzug == nil || !m.ueberzug.IsAvailable() {
		return m
	}

	// Compute the preview area coordinates:
	// The right panel starts at x = leftPanelWidth + 3 (border + gap)
	// Image should start below the text info, roughly at y = infoLines + 3
	leftWidth := m.width*2/5 - 2
	if leftWidth < 20 {
		leftWidth = 20
	}

	// Right panel x position (after left panel + border + space)
	imgX := leftWidth + 4
	// Start image below the metadata text (header + separator + ~8 info lines)
	imgY := 12
	// Image dimensions in cells
	imgW := m.width - imgX - 2
	imgH := m.height - imgY - 4

	if imgW < 5 || imgH < 3 {
		return m
	}

	m.ueberzug.Show(imagePath, imgX, imgY, imgW, imgH)
	return m
}

// updatePreview fetches preview info for the current file
func (m Model) updatePreview() (Model, tea.Cmd) {
	f := m.currentFile()
	if f == nil {
		m = m.hideImage()
		m.previewInfo = ""
		m.previewFile = ""
		return m, nil
	}

	// Don't re-fetch if already cached
	if f.Path == m.previewFile {
		return m, nil
	}

	// Clear old image before showing new one
	m = m.hideImage()
	m.previewFile = f.Path

	if f.IsDir {
		entries, err := os.ReadDir(f.Path)
		if err != nil {
			m.previewInfo = "Cannot read directory"
			return m, nil
		}
		var lines []string
		lines = append(lines, fmt.Sprintf("📁 %s/ (%d items)", f.Name, len(entries)))
		lines = append(lines, "")
		for i, e := range entries {
			if i >= 20 {
				lines = append(lines, fmt.Sprintf("  ... and %d more", len(entries)-20))
				break
			}
			prefix := "  "
			if e.IsDir() {
				prefix = "📁"
			}
			lines = append(lines, fmt.Sprintf("%s %s", prefix, e.Name()))
		}
		m.previewInfo = strings.Join(lines, "\n")
		return m, nil
	}

	// Build text info
	var lines []string
	lines = append(lines, fmt.Sprintf("📄 %s", f.Name))
	lines = append(lines, fmt.Sprintf("   Size: %s", formatSize(f.Size)))
	lines = append(lines, fmt.Sprintf("   Type: %s", preview.FileType(f.Name)))

	meta := f.Meta
	if meta.Resolution != "" {
		lines = append(lines, fmt.Sprintf("   Resolution: %s", meta.Resolution))
	}
	if meta.Year != "" {
		lines = append(lines, fmt.Sprintf("   Year: %s", meta.Year))
	}
	if meta.ReleaseDate != "" {
		lines = append(lines, fmt.Sprintf("   Date: %s", meta.ReleaseDate))
	}
	if meta.Source != "" {
		lines = append(lines, fmt.Sprintf("   Source: %s", meta.Source))
	}
	if meta.CleanTitle != "" {
		lines = append(lines, fmt.Sprintf("   Title: %s", meta.CleanTitle))
	}

	m.previewInfo = strings.Join(lines, "\n")

	// For video files: get ffprobe info + extract thumbnail async
	if preview.IsVideo(f.Name) {
		info, err := preview.GetVideoInfo(f.Path)
		if err == nil && info != "" {
			m.previewInfo += "\n\n" + info
		}

		path := f.Path
		return m, func() tea.Msg {
			thumbPath, err := preview.ExtractThumbnail(path)
			if err != nil {
				return thumbnailMsg{err: err}
			}
			return thumbnailMsg{path: thumbPath, forFile: path}
		}
	}

	// For image files: display directly via überzug
	if preview.IsImage(f.Name) {
		// Use absolute path for überzug
		absPath, err := filepath.Abs(f.Path)
		if err == nil {
			m = m.showImage(absPath)
		} else {
			m = m.showImage(f.Path)
		}
		return m, nil
	}

	return m, nil
}

type thumbnailMsg struct {
	path    string
	forFile string
	err     error
}

func formatSize(bytes int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
	)
	switch {
	case bytes >= GB:
		return fmt.Sprintf("%.1f GB", float64(bytes)/float64(GB))
	case bytes >= MB:
		return fmt.Sprintf("%.1f MB", float64(bytes)/float64(MB))
	case bytes >= KB:
		return fmt.Sprintf("%.1f KB", float64(bytes)/float64(KB))
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}

// Styles — One Dark theme
var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FF8C00")).
			Padding(0, 1)

	statusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#98C379"))

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E06C75"))

	selectedStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#61AFEF"))

	cursorStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#282C34")).
			Background(lipgloss.Color("#61AFEF"))

	dirStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#61AFEF")).
			Bold(true)

	videoStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#C678DD"))

	imageStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#98C379"))

	dimStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#5C6370"))

	panelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#3E4452"))

	activePanelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#61AFEF"))

	formLabelStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E5C07B")).
			Bold(true)

	formValueStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#ABB2BF"))

	prefixHighlight = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#282C34")).
			Background(lipgloss.Color("#E5C07B"))

	prefixNormal = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#ABB2BF"))

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#5C6370"))

	previewHeaderStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E5C07B")).
			Bold(true)

	batchMarkerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E5C07B")).
			Bold(true)
)
