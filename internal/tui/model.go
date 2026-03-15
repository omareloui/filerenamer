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
	ModeBrowse    Mode = iota // browsing files
	ModePrefix                // selecting prefix from list
	ModeCreator               // entering creator name
	ModeTitle                 // editing title
	ModeYear                  // editing year
	ModeResolution            // editing resolution
	ModeConfirm               // confirming rename
	ModeCustomPrefix          // entering a custom prefix
	ModeBatch                 // batch mode: apply same prefix/creator to selected files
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
	mode      Mode
	dir       string
	files     []FileEntry
	cursor    int
	scroll    int
	maxVisible int

	// Config
	cfg *config.Config

	// Rename form state
	prefixIdx     int
	prefixScroll  int
	creatorInput  textinput.Model
	titleInput    textinput.Model
	yearInput     textinput.Model
	resInput      textinput.Model
	customPrefixInput textinput.Model
	selectedPrefix string

	// Preview cache
	previewInfo  string
	previewThumb string // kitty escape sequence
	previewFile  string // which file the preview is for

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

	customPrefixInput := textinput.New()
	customPrefixInput.Placeholder = "Custom prefix"
	customPrefixInput.CharLimit = 50

	m := Model{
		mode:          ModeBrowse,
		dir:           dir,
		cfg:           cfg,
		creatorInput:  creatorInput,
		titleInput:    titleInput,
		yearInput:     yearInput,
		resInput:      resInput,
		customPrefixInput: customPrefixInput,
		maxVisible:    20,
	}

	m.loadFiles()
	return m
}

func (m *Model) loadFiles() {
	entries, err := os.ReadDir(m.dir)
	if err != nil {
		m.errMsg = fmt.Sprintf("Error reading directory: %v", err)
		return
	}

	m.files = nil
	for _, e := range entries {
		// Skip hidden files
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

	// Pre-fill fields from parsed metadata
	m.titleInput.SetValue(meta.CleanTitle)
	m.yearInput.SetValue(meta.Year)
	m.resInput.SetValue(meta.Resolution)
	m.creatorInput.SetValue("")
	m.selectedPrefix = ""
	m.prefixIdx = 0
	m.prefixScroll = 0

	m.mode = ModePrefix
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

	// Check if destination already exists
	if _, err := os.Stat(newPath); err == nil {
		m.errMsg = fmt.Sprintf("File already exists: %s", newName)
		return
	}

	if err := os.Rename(f.Path, newPath); err != nil {
		m.errMsg = fmt.Sprintf("Rename failed: %v", err)
		return
	}

	// Save to history for undo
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

// updatePreview fetches preview info for the current file
func (m *Model) updatePreview() tea.Cmd {
	f := m.currentFile()
	if f == nil {
		m.previewInfo = ""
		m.previewThumb = ""
		m.previewFile = ""
		return nil
	}

	// Don't re-fetch if already cached
	if f.Path == m.previewFile {
		return nil
	}

	m.previewFile = f.Path
	m.previewThumb = ""

	if f.IsDir {
		// List directory contents as preview
		entries, err := os.ReadDir(f.Path)
		if err != nil {
			m.previewInfo = "Cannot read directory"
			return nil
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
			} else {
				prefix = "  "
			}
			lines = append(lines, fmt.Sprintf("%s %s", prefix, e.Name()))
		}
		m.previewInfo = strings.Join(lines, "\n")
		return nil
	}

	// File preview info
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

	// For video files, try to get ffprobe info and thumbnail
	if preview.IsVideo(f.Name) {
		info, err := preview.GetVideoInfo(f.Path)
		if err == nil && info != "" {
			m.previewInfo += "\n\n" + info
		}

		// Return a command that extracts thumbnail asynchronously
		path := f.Path
		return func() tea.Msg {
			thumbPath, err := preview.ExtractThumbnail(path)
			if err != nil {
				return thumbnailMsg{err: err}
			}
			return thumbnailMsg{path: thumbPath, forFile: path}
		}
	}

	// For image files, display directly
	if preview.IsImage(f.Name) {
		return func() tea.Msg {
			return thumbnailMsg{path: f.Path, forFile: f.Path}
		}
	}

	return nil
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

// Styles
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
