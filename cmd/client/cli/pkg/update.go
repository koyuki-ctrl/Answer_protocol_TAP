package pkg

import (
	"strings"

	tea "charm.land/bubbletea/v2"
)

func leftWidth(w int) int {
	return w * 80 / 100
}

// addLine ajoute une ligne et reste collé en bas.
func (m *Model) addLine(line string) {
	m.history = append(m.history, line)
	m.vp.SetContent(strings.Join(m.history, "\n"))
	m.vp.GotoBottom()
}

func (m *Model) clearHistory() {
	m.history = nil
	m.vp.SetContent("")
	m.vp.GotoTop()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.wterm, m.hterm = msg.Width, msg.Height

		// input : boîte - 2 (bordures) - 1 (padding) - 2 (prompt "> ")
		m.input.SetWidth(max(leftWidth(m.wterm)-5, 1))

		// viewport : boîte - 2 (bordures) - 1 (padding), et h - 3 en hauteur
		m.vp.SetWidth(max(leftWidth(m.wterm)-3, 1))
		m.vp.SetHeight(max(m.hterm-3, 1))
		m.vp.SetContent(strings.Join(m.history, "\n"))
		m.vp.GotoBottom()
		return m, nil

	case tea.MouseWheelMsg:
		var cmd tea.Cmd
		m.vp, cmd = m.vp.Update(msg)
		return m, cmd
	case serverLineMsg:
		m.addLine("S: " + string(msg))
		return m, waitForLine(m.reader)

	case serverErrMsg:
		m.addLine("Connexion lost : " + msg.err.Error())
		return m, nil
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "enter":
			if v := m.input.Value(); v != "" {
				m.addLine("C: " + v)
				m.input.Reset()
				return m, sendLine(m.conn, v)
			}
		case "ctrl+r":
			m.clearHistory()
			return m, nil
		}
	}

	// tout le reste (touches, blink du curseur...) va à l'input
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}
