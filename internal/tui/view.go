package tui

import (
	"filerenamer/internal/parser"
	"filerenamer/internal/preview"
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// View implements tea.Model
func (m Model) View() string {
	if m.quitting {
		return ""
	}

	if m.width == 0 {
		return "Loading..."
	}

	switch m.mode {
	case ModeBrowse:
		return m.viewBrowse()
	case ModePrefix, ModeCustomPrefix:
		return m.viewPrefix()
	case ModeCreator, ModeTitle, ModeYear, ModeResolution:
		return m.viewRenameForm()
	case ModeConfirm:
		return m.viewConfirm()
	default:
		return m.viewBrowse()
	}
}

// --- Browse View ---

func (m Model) viewBrowse() string {
	leftWidth := m.width*2/5 - 2
	rightWidth := m.width - leftWidth - 5
	contentHeight := m.height - 4

	if leftWidth < 20 {
		leftWidth = 20
	}
	if rightWidth < 20 {
		rightWidth = 20
	}

	// === Left Panel: File List ===
	var leftLines []string

	headerLine := titleStyle.Render(fmt.Sprintf("📂 %s", truncate(m.dir, leftWidth-4)))
	leftLines = append(leftLines, headerLine)
	leftLines = append(leftLines, dimStyle.Render(strings.Repeat("─", leftWidth-2)))

	visibleEnd := m.scroll + m.maxVisible
	if visibleEnd > len(m.files) {
		visibleEnd = len(m.files)
	}

	for i := m.scroll; i < visibleEnd; i++ {
		f := m.files[i]
		name := f.Name

		// Truncate long names
		maxNameLen := leftWidth - 6
		if maxNameLen < 10 {
			maxNameLen = 10
		}
		displayName := truncate(name, maxNameLen)

		// Selection marker for batch ops
		marker := "  "
		if f.Selected {
			marker = batchMarkerStyle.Render("● ")
		}

		var line string
		if i == m.cursor {
			line = cursorStyle.Render(fmt.Sprintf(" %s%s ", marker, displayName))
			// Pad to full width
			padLen := leftWidth - lipgloss.Width(line)
			if padLen > 0 {
				line += cursorStyle.Render(strings.Repeat(" ", padLen))
			}
		} else if f.IsDir {
			line = fmt.Sprintf(" %s%s", marker, dirStyle.Render(displayName+"/"))
		} else if preview.IsVideo(f.Name) {
			line = fmt.Sprintf(" %s%s", marker, videoStyle.Render(displayName))
		} else if preview.IsImage(f.Name) {
			line = fmt.Sprintf(" %s%s", marker, imageStyle.Render(displayName))
		} else {
			line = fmt.Sprintf(" %s%s", marker, displayName)
		}

		leftLines = append(leftLines, line)
	}

	// Pad remaining lines
	for len(leftLines) < contentHeight {
		leftLines = append(leftLines, "")
	}

	// Scrollbar indicator
	if len(m.files) > m.maxVisible {
		scrollInfo := dimStyle.Render(fmt.Sprintf(" %d/%d", m.cursor+1, len(m.files)))
		if len(leftLines) > 0 {
			leftLines[len(leftLines)-1] = scrollInfo
		}
	}

	leftContent := strings.Join(leftLines, "\n")
	leftPanel := panelStyle.Width(leftWidth).Height(contentHeight).Render(leftContent)

	// === Right Panel: Preview ===
	var rightLines []string

	rightLines = append(rightLines, previewHeaderStyle.Render("Preview"))
	rightLines = append(rightLines, dimStyle.Render(strings.Repeat("─", rightWidth-2)))

	if m.previewInfo != "" {
		for _, line := range strings.Split(m.previewInfo, "\n") {
			rightLines = append(rightLines, truncate(line, rightWidth-2))
		}
	} else {
		rightLines = append(rightLines, dimStyle.Render("  Select a file to preview"))
	}

	// If we have a kitty thumbnail, add a marker
	if m.previewThumb != "" {
		rightLines = append(rightLines, "")
		rightLines = append(rightLines, dimStyle.Render("  [Thumbnail displayed via Kitty protocol]"))
	}

	for len(rightLines) < contentHeight {
		rightLines = append(rightLines, "")
	}

	rightContent := strings.Join(rightLines, "\n")
	rightPanel := panelStyle.Width(rightWidth).Height(contentHeight).Render(rightContent)

	// Combine panels
	body := lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, " ", rightPanel)

	// === Status Bar ===
	var statusLine string
	if m.errMsg != "" {
		statusLine = errorStyle.Render(" ✗ " + m.errMsg)
	} else if m.statusMsg != "" {
		statusLine = statusStyle.Render(" ✓ " + m.statusMsg)
	}

	// === Help Bar ===
	help := helpStyle.Render(
		" j/k:navigate  enter/l:open  h:back  r:rename  space:select  u:undo  R:refresh  q:quit",
	)

	// Kitty image output (if any)
	kittyOutput := ""
	if m.previewThumb != "" {
		kittyOutput = m.previewThumb
	}

	return body + "\n" + statusLine + "\n" + help + kittyOutput
}

// --- Prefix Selection View ---

func (m Model) viewPrefix() string {
	width := m.width - 4
	height := m.height - 4

	var lines []string

	f := m.currentFile()
	fileName := ""
	if f != nil {
		fileName = f.Name
	}

	lines = append(lines, titleStyle.Render("Select Prefix"))
	lines = append(lines, "")
	lines = append(lines, dimStyle.Render(fmt.Sprintf("  File: %s", truncate(fileName, width-10))))
	lines = append(lines, "")

	if m.mode == ModeCustomPrefix {
		lines = append(lines, formLabelStyle.Render("  Custom Prefix:"))
		lines = append(lines, "  "+m.customPrefixInput.View())
		lines = append(lines, "")
		lines = append(lines, helpStyle.Render("  enter:confirm  esc:back"))
	} else {
		prefixes := m.cfg.Prefixes
		maxVisible := height - 10
		if maxVisible < 5 {
			maxVisible = 5
		}

		visibleEnd := m.prefixScroll + maxVisible
		if visibleEnd > len(prefixes) {
			visibleEnd = len(prefixes)
		}

		for i := m.prefixScroll; i < visibleEnd; i++ {
			p := prefixes[i]
			if i == m.prefixIdx {
				lines = append(lines, "  "+prefixHighlight.Render(fmt.Sprintf(" [%s] ", p)))
			} else {
				lines = append(lines, "  "+prefixNormal.Render(fmt.Sprintf("  [%s]  ", p)))
			}
		}

		if len(prefixes) > maxVisible {
			lines = append(lines, dimStyle.Render(fmt.Sprintf("  %d/%d", m.prefixIdx+1, len(prefixes))))
		}

		lines = append(lines, "")
		lines = append(lines, helpStyle.Render("  j/k:navigate  enter:select  n:skip  c:custom  esc:cancel"))
	}

	content := strings.Join(lines, "\n")
	return activePanelStyle.Width(width).Height(height).Render(content)
}

// --- Rename Form View ---

func (m Model) viewRenameForm() string {
	width := m.width - 4
	height := m.height - 4

	var lines []string

	f := m.currentFile()
	if f == nil {
		return "No file selected"
	}

	lines = append(lines, titleStyle.Render("Rename File"))
	lines = append(lines, "")
	lines = append(lines, dimStyle.Render(fmt.Sprintf("  Original: %s", truncate(f.Name, width-14))))
	lines = append(lines, "")

	// Show each field with active indicator
	fields := []struct {
		label string
		mode  Mode
		view  string
		value string
	}{
		{"Prefix", ModePrefix, "", m.selectedPrefix},
		{"Creator", ModeCreator, m.creatorInput.View(), m.creatorInput.Value()},
		{"Title", ModeTitle, m.titleInput.View(), m.titleInput.Value()},
		{"Year", ModeYear, m.yearInput.View(), m.yearInput.Value()},
		{"Resolution", ModeResolution, m.resInput.View(), m.resInput.Value()},
	}

	for _, field := range fields {
		indicator := "  "
		if field.mode == m.mode {
			indicator = "▸ "
		}

		label := formLabelStyle.Render(field.label + ":")

		if field.mode == ModePrefix {
			// Prefix is already selected, just display it
			val := field.value
			if val == "" {
				val = dimStyle.Render("(none)")
			} else {
				val = formValueStyle.Render("[" + val + "]")
			}
			lines = append(lines, fmt.Sprintf("  %s%s %s", indicator, label, val))
		} else if field.mode == m.mode {
			// Active text input
			lines = append(lines, fmt.Sprintf("  %s%s", indicator, label))
			lines = append(lines, "    "+field.view)
		} else {
			// Inactive field, show current value
			val := field.value
			if val == "" {
				val = dimStyle.Render("(empty)")
			} else {
				val = formValueStyle.Render(val)
			}
			lines = append(lines, fmt.Sprintf("  %s%s %s", indicator, label, val))
		}
		lines = append(lines, "")
	}

	// Live preview of new name
	lines = append(lines, dimStyle.Render("  "+strings.Repeat("─", width-6)))
	newName := parser.BuildNewName(
		m.selectedPrefix,
		m.creatorInput.Value(),
		m.titleInput.Value(),
		m.yearInput.Value(),
		m.resInput.Value(),
		f.Meta.Extension,
	)
	lines = append(lines, "")
	lines = append(lines, formLabelStyle.Render("  Preview:"))
	lines = append(lines, "  "+selectedStyle.Render(truncate(newName, width-6)))

	lines = append(lines, "")
	lines = append(lines, helpStyle.Render("  enter/tab:next  esc:back"))

	content := strings.Join(lines, "\n")
	return activePanelStyle.Width(width).Height(height).Render(content)
}

// --- Confirm View ---

func (m Model) viewConfirm() string {
	width := m.width - 4
	height := m.height - 4

	var lines []string

	f := m.currentFile()
	if f == nil {
		return "No file selected"
	}

	lines = append(lines, titleStyle.Render("Confirm Rename"))
	lines = append(lines, "")
	lines = append(lines, dimStyle.Render("  From:"))
	lines = append(lines, "  "+errorStyle.Render(truncate(f.Name, width-6)))
	lines = append(lines, "")

	newName := parser.BuildNewName(
		m.selectedPrefix,
		m.creatorInput.Value(),
		m.titleInput.Value(),
		m.yearInput.Value(),
		m.resInput.Value(),
		f.Meta.Extension,
	)

	lines = append(lines, dimStyle.Render("  To:"))
	lines = append(lines, "  "+statusStyle.Render(truncate(newName, width-6)))
	lines = append(lines, "")
	lines = append(lines, "")
	lines = append(lines, formLabelStyle.Render("  Proceed? (y/n/e to edit)"))
	lines = append(lines, "")
	lines = append(lines, helpStyle.Render("  y/enter:confirm  n/esc:cancel  e:edit"))

	content := strings.Join(lines, "\n")
	return activePanelStyle.Width(width).Height(height).Render(content)
}

// --- Helpers ---

func truncate(s string, maxLen int) string {
	if maxLen <= 0 {
		return ""
	}
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}

// kittyImageForPreview wraps the kitty protocol with positioning
func kittyImageForPreview(imagePath string, termWidth, termHeight int) (string, error) {
	// Display in right half, leave some margin
	cols := termWidth / 3
	rows := termHeight / 3
	if cols < 10 {
		cols = 10
	}
	if rows < 5 {
		rows = 5
	}

	return preview.KittyImageProtocol(imagePath, cols, rows)
}
