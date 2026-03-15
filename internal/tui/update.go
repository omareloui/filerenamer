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
		firstSize := m.width == 0
		m.width = msg.Width
		m.height = msg.Height
		m.maxVisible = msg.Height - 6
		if m.maxVisible < 5 {
			m.maxVisible = 5
		}
		if firstSize {
			// Trigger initial preview now that we have terminal dimensions
			var cmd tea.Cmd
			m, cmd = m.updatePreview()
			return m, cmd
		}
		// Re-position the image overlay if one is being shown
		if m.previewImgPath != "" {
			m = m.showImage(m.previewImgPath)
		}
		return m, nil

	case thumbnailMsg:
		if msg.err == nil && msg.forFile == m.previewFile {
			m = m.showImage(msg.path)
		}
		return m, nil

	case tea.KeyMsg:
		m.errMsg = ""

		switch m.mode {
		case ModeBrowse:
			return m.updateBrowse(msg)
		case ModePrefix:
			return m.updatePrefix(msg)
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
		m = m.hideImage()
		return m, tea.Quit

	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
			m.adjustScroll()
			var cmd tea.Cmd
			m, cmd = m.updatePreview()
			return m, cmd
		}

	case "down", "j":
		if m.cursor < len(m.files)-1 {
			m.cursor++
			m.adjustScroll()
			var cmd tea.Cmd
			m, cmd = m.updatePreview()
			return m, cmd
		}

	case "home", "g":
		m.cursor = 0
		m.scroll = 0
		var cmd tea.Cmd
		m, cmd = m.updatePreview()
		return m, cmd

	case "end", "G":
		m.cursor = len(m.files) - 1
		m.adjustScroll()
		var cmd tea.Cmd
		m, cmd = m.updatePreview()
		return m, cmd

	case "pgup", "ctrl+u":
		m.cursor -= m.maxVisible / 2
		if m.cursor < 0 {
			m.cursor = 0
		}
		m.adjustScroll()
		var cmd tea.Cmd
		m, cmd = m.updatePreview()
		return m, cmd

	case "pgdown", "ctrl+d":
		m.cursor += m.maxVisible / 2
		if m.cursor >= len(m.files) {
			m.cursor = len(m.files) - 1
		}
		m.adjustScroll()
		var cmd tea.Cmd
		m, cmd = m.updatePreview()
		return m, cmd

	case "enter", "l":
		f := m.currentFile()
		if f != nil && f.IsDir {
			m.dir = f.Path
			m.loadFiles()
			var cmd tea.Cmd
			m, cmd = m.updatePreview()
			return m, cmd
		}
		if f != nil && !f.IsDir {
			m.startRename()
			return m, nil
		}

	case "h", "backspace":
		parent := filepath.Dir(m.dir)
		if parent != m.dir {
			m.dir = parent
			m.loadFiles()
			var cmd tea.Cmd
			m, cmd = m.updatePreview()
			return m, cmd
		}

	case "r":
		f := m.currentFile()
		if f != nil && !f.IsDir {
			m.startRename()
			return m, nil
		}

	case "u", "ctrl+z":
		m.undoLast()
		return m, nil

	case "space":
		f := m.currentFile()
		if f != nil && !f.IsDir {
			m.files[m.cursor].Selected = !m.files[m.cursor].Selected
			if m.cursor < len(m.files)-1 {
				m.cursor++
				m.adjustScroll()
			}
			var cmd tea.Cmd
			m, cmd = m.updatePreview()
			return m, cmd
		}

	case "R":
		m.loadFiles()
		m.statusMsg = "Refreshed"
		var cmd tea.Cmd
		m, cmd = m.updatePreview()
		return m, cmd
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
	maxPrefixVisible := m.maxVisible - 7

	switch msg.String() {
	case "esc":
		if m.prefixSearchInput.Value() != "" {
			// First Esc clears the search
			m.prefixSearchInput.SetValue("")
			m.prefixIdx = 0
			m.prefixScroll = 0
			return m, nil
		}
		m.mode = ModeBrowse
		m.statusMsg = "Rename cancelled"
		m.prefixSearchInput.Blur()
		var cmd tea.Cmd
		m, cmd = m.updatePreview()
		return m, cmd

	case "enter":
		filtered := m.filteredPrefixes()
		if len(filtered) > 0 && m.prefixIdx < len(filtered) {
			m.selectedPrefix = filtered[m.prefixIdx]
		} else {
			// Use the raw query as a custom prefix
			val := m.prefixSearchInput.Value()
			if val != "" {
				m.selectedPrefix = val
				m.cfg.Prefixes = append(m.cfg.Prefixes, val)
				m.cfg.Save()
			} else {
				m.selectedPrefix = ""
			}
		}
		m.prefixSearchInput.Blur()
		m.mode = ModeCreator
		m.creatorInput.Focus()
		return m, textinput.Blink

	case "ctrl+n", "tab":
		// Skip prefix
		m.selectedPrefix = ""
		m.prefixSearchInput.Blur()
		m.mode = ModeCreator
		m.creatorInput.Focus()
		return m, textinput.Blink

	case "up":
		if m.prefixIdx > 0 {
			m.prefixIdx--
			if m.prefixIdx < m.prefixScroll {
				m.prefixScroll = m.prefixIdx
			}
		}
		return m, nil

	case "down":
		filtered := m.filteredPrefixes()
		if m.prefixIdx < len(filtered)-1 {
			m.prefixIdx++
			if m.prefixIdx >= m.prefixScroll+maxPrefixVisible {
				m.prefixScroll = m.prefixIdx - maxPrefixVisible + 1
			}
		}
		return m, nil
	}

	// All other keys go to the search input
	prevQuery := m.prefixSearchInput.Value()
	var cmd tea.Cmd
	m.prefixSearchInput, cmd = m.prefixSearchInput.Update(msg)
	if m.prefixSearchInput.Value() != prevQuery {
		// Query changed — reset selection to top of filtered list
		m.prefixIdx = 0
		m.prefixScroll = 0
	}
	return m, cmd
}

// --- Creator Input Mode ---

func (m Model) updateCreator(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = ModePrefix
		m.creatorInput.Blur()
		m.prefixSearchInput.Focus()
		return m, textinput.Blink

	case "enter", "tab":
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
		var cmd tea.Cmd
		m, cmd = m.updatePreview()
		return m, cmd

	case "n", "esc":
		m.mode = ModeBrowse
		m.statusMsg = "Rename cancelled"
		var cmd tea.Cmd
		m, cmd = m.updatePreview()
		return m, cmd

	case "e":
		m.mode = ModePrefix
		m.prefixSearchInput.Focus()
		return m, textinput.Blink
	}

	return m, nil
}
