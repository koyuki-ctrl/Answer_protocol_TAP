package pkg

import (
	"fmt"
	"image/color"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func boxWithTitle(title, content string, footer string, w, h int, c color.Color) string {
	if w < 4 || h < 3 {
		return ""
	}
	b := lipgloss.RoundedBorder()
	colored := lipgloss.NewStyle().Foreground(c)
	innerH := h - 2 // hauteur utile : sans la ligne du haut ni la bordure du bas
	if footer != "" {
		// la zone de contenu prend tout sauf la ligne du footer,
		// ce qui pousse le footer tout en bas
		content = lipgloss.NewStyle().
			Height(innerH - 1).
			MaxHeight(innerH - 1).
			Render(content)
		content = lipgloss.JoinVertical(lipgloss.Left, content, footer)
	}

	body := lipgloss.NewStyle().
		Border(b).
		BorderTop(false).
		BorderForeground(c).
		PaddingLeft(1).
		Width(w).      // v2 : inclut la bordure
		Height(h - 1). // -1 pour la ligne du haut dessinée à la main
		Render(content)

	label := " " + title + " "
	remaining := w - 3 - lipgloss.Width(label)
	if remaining < 0 {
		remaining = 0
	}
	top := b.TopLeft + b.Top + label + strings.Repeat(b.Top, remaining) + b.TopRight

	return colored.Render(top) + "\n" + body
}

func DrawBoxBorder(m Model) string {
	leftW := m.wterm * 80 / 100
	rightW := m.wterm - leftW

	left := boxWithTitle("ANSWER PROTOCOL CLI", m.vp.View(), m.input.View(), leftW, m.hterm, lipgloss.Color("#4bbef3"))
	right := boxWithTitle("42TAP COMMANDS", COMMANDS, "", rightW, m.hterm, lipgloss.Color("#4bbef3"))

	return lipgloss.JoinHorizontal(lipgloss.Top, left, right)
}

func terminalSizeChecker(m Model) (string, bool) {
	if m.wterm < 80 || m.hterm < 24 {
		warning := lipgloss.NewStyle().
			Bold(true).
			Align(lipgloss.Center).
			Render(fmt.Sprintf(
				"Your Terminal is small — 80 x 24 is required\n"+
					"Your current Terminal: %d x %d",
				m.wterm, m.hterm,
			))
		return lipgloss.Place(m.wterm, m.hterm, lipgloss.Center, lipgloss.Center, warning), true
	}
	return "", false
}

func (m Model) View() tea.View {
	var content string
	if warning, tooSmall := terminalSizeChecker(m); tooSmall {
		content = warning
	} else {
		content = DrawBoxBorder(m)
	}

	s := tea.NewView(content)
	s.AltScreen = true
	s.MouseMode = tea.MouseModeCellMotion
	return s
}
