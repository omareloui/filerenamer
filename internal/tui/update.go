package tui

import (
	"path/filepath"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// Update implements tea.Model
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.maxVisible = msg.Height - 6 // account for header, footer, borders
		if m.maxVisible < 5 {
			m.maxVisible = 5
		}
		return m, nil

	case thumbnailMsg:
		if msg.err == nil && msg.forFile == m.previewFile {
			kittySeq, err := kittyImageForPreview(msg.path, m.width, m.height)
			if err == nil {
				m.previewThumb = kittySeq
			}
		}
		return m, nil

	case tea.KeyMsg:
		// Clear transient messages on any keypress
		m.errMsg = ""

		switch m.mode {
		case ModeBrowse:
			return m.updateBrowse(msg)
		case ModePrefix:
			return m.updatePrefix(msg)
		case ModeCustomPrefix:
			return m.updateCustomPrefix(msg)
		case ModeCreator:
			return m.updateCreator(msg)
		case ModeTitle:
			return m.updateTitle(msg)
		case ModeYear:
			return m.updateYear(msg)
		case ModeResolution:
			return m.updateResolution(msg)
		case ModeConfirm:
			return m.updateConfirm(msg)
		}
	}

	return m, nil
}

// --- Browse Mode ---

func (m Model) updateBrowse(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		m.quitting = true
		return m, tea.Quit

	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
			m.adjustScroll()
			return m, m.updatePreview()
		}

	case "down", "j":
		if m.cursor < len(m.files)-1 {
			m.cursor++
			m.adjustScroll()
			return m, m.updatePreview()
		}

	case "home", "g":
		m.cursor = 0
		m.scroll = 0
		return m, m.updatePreview()

	case "end", "G":
		m.cursor = len(m.files) - 1
		m.adjustScroll()
		return m, m.updatePreview()

	case "pgup", "ctrl+u":
		m.cursor -= m.maxVisible / 2
		if m.cursor < 0 {
			m.cursor = 0
		}
		m.adjustScroll()
		return m, m.updatePreview()

	case "pgdown", "ctrl+d":
		m.cursor += m.maxVisible / 2
		if m.cursor >= len(m.files) {
			m.cursor = len(m.files) - 1
		}
		m.adjustScroll()
		return m, m.updatePreview()

	case "enter", "l":
		f := m.currentFile()
		if f != nil && f.IsDir {
			m.dir = f.Path
			m.loadFiles()
			return m, m.updatePreview()
		}
		// On a file: start rename
		if f != nil && !f.IsDir {
			m.startRename()
			return m, nil
		}

	case "h", "backspace":
		// Go to parent directory
		parent := filepath.Dir(m.dir)
		if parent != m.dir {
			m.dir = parent
			m.loadFiles()
			return m, m.updatePreview()
		}

	case "r":
		// Start rename
		f := m.currentFile()
		if f != nil && !f.IsDir {
			m.startRename()
			return m, nil
		}

	case "u", "ctrl+z":
		m.undoLast()
		return m, nil

	case "space":
		// Toggle selection for batch operations
		f := m.currentFile()
		if f != nil && !f.IsDir {
			m.files[m.cursor].Selected = !m.files[m.cursor].Selected
			// Move cursor down after toggle
			if m.cursor < len(m.files)-1 {
				m.cursor++
				m.adjustScroll()
			}
			return m, m.updatePreview()
		}

	case "R":
		// Refresh file list
		m.loadFiles()
		m.statusMsg = "Refreshed"
		return m, m.updatePreview()
	}

	return m, nil
}

func (m *Model) adjustScroll() {
	if m.cursor < m.scroll {
		m.scroll = m.cursor
	}
	if m.cursor >= m.scroll+m.maxVisible {
		m.scroll = m.cursor - m.maxVisible + 1
	}
}

// --- Prefix Selection Mode ---

func (m Model) updatePrefix(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	prefixes := m.cfg.Prefixes
	maxPrefixVisible := m.maxVisible - 4

	switch msg.String() {
	case "esc":
		m.mode = ModeBrowse
		m.statusMsg = "Rename cancelled"
		return m, nil

	case "up", "k":
		if m.prefixIdx > 0 {
			m.prefixIdx--
			if m.prefixIdx < m.prefixScroll {
				m.prefixScroll = m.prefixIdx
			}
		}

	case "down", "j":
		if m.prefixIdx < len(prefixes)-1 {
			m.prefixIdx++
			if m.prefixIdx >= m.prefixScroll+maxPrefixVisible {
				m.prefixScroll = m.prefixIdx - maxPrefixVisible + 1
			}
		}

	case "enter":
		if m.prefixIdx >= 0 && m.prefixIdx < len(prefixes) {
			m.selectedPrefix = prefixes[m.prefixIdx]
		}
		m.mode = ModeCreator
		m.creatorInput.Focus()
		return m, textinput.Blink

	case "n":
		// No prefix / skip
		m.selectedPrefix = ""
		m.mode = ModeCreator
		m.creatorInput.Focus()
		return m, textinput.Blink

	case "c":
		// Custom prefix
		m.mode = ModeCustomPrefix
		m.customPrefixInput.SetValue("")
		m.customPrefixInput.Focus()
		return m, textinput.Blink
	}

	return m, nil
}

// --- Custom Prefix Mode ---

func (m Model) updateCustomPrefix(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = ModePrefix
		return m, nil

	case "enter":
		val := m.customPrefixInput.Value()
		if val != "" {
			m.selectedPrefix = val
			// Also add to config for future use
			m.cfg.Prefixes = append(m.cfg.Prefixes, val)
			m.cfg.Save()
		}
		m.mode = ModeCreator
		m.creatorInput.Focus()
		return m, textinput.Blink
	}

	var cmd tea.Cmd
	m.customPrefixInput, cmd = m.customPrefixInput.Update(msg)
	return m, cmd
}

// --- Creator Input Mode ---

func (m Model) updateCreator(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = ModePrefix
		m.creatorInput.Blur()
		return m, nil

	case "enter":
		m.creatorInput.Blur()
		m.mode = ModeTitle
		m.titleInput.Focus()
		return m, textinput.Blink

	case "tab":
		// Skip to next field
		m.creatorInput.Blur()
		m.mode = ModeTitle
		m.titleInput.Focus()
		return m, textinput.Blink
	}

	var cmd tea.Cmd
	m.creatorInput, cmd = m.creatorInput.Update(msg)
	return m, cmd
}

// --- Title Input Mode ---

func (m Model) updateTitle(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = ModeCreator
		m.titleInput.Blur()
		m.creatorInput.Focus()
		return m, textinput.Blink

	case "enter", "tab":
		m.titleInput.Blur()
		m.mode = ModeYear
		m.yearInput.Focus()
		return m, textinput.Blink
	}

	var cmd tea.Cmd
	m.titleInput, cmd = m.titleInput.Update(msg)
	return m, cmd
}

// --- Year Input Mode ---

func (m Model) updateYear(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = ModeTitle
		m.yearInput.Blur()
		m.titleInput.Focus()
		return m, textinput.Blink

	case "enter", "tab":
		m.yearInput.Blur()
		m.mode = ModeResolution
		m.resInput.Focus()
		return m, textinput.Blink
	}

	var cmd tea.Cmd
	m.yearInput, cmd = m.yearInput.Update(msg)
	return m, cmd
}

// --- Resolution Input Mode ---

func (m Model) updateResolution(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = ModeYear
		m.resInput.Blur()
		m.yearInput.Focus()
		return m, textinput.Blink

	case "enter", "tab":
		m.resInput.Blur()
		m.mode = ModeConfirm
		return m, nil
	}

	var cmd tea.Cmd
	m.resInput, cmd = m.resInput.Update(msg)
	return m, cmd
}

// --- Confirm Mode ---

func (m Model) updateConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "enter":
		m.executeRename()
		return m, m.updatePreview()

	case "n", "esc":
		m.mode = ModeBrowse
		m.statusMsg = "Rename cancelled"
		return m, nil

	case "e":
		// Go back to edit
		m.mode = ModePrefix
		return m, nil
	}

	return m, nil
}
