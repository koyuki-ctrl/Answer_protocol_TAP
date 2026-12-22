package pkg

import (
	"bufio"
	"net"
	"strings"

	tea "charm.land/bubbletea/v2"
)

type serverLineMsg string
type serverErrMsg struct{ err error }

// waitForLine bloque jusqu'à recevoir une ligne du serveur.
func waitForLine(r *bufio.Reader) tea.Cmd {
	return func() tea.Msg {
		line, err := r.ReadString('\n')
		if err != nil {
			return serverErrMsg{err}
		}
		return serverLineMsg(strings.TrimRight(line, "\r\n"))
	}
}

// sendLine envoie une commande au serveur (terminée par \n).
func sendLine(conn net.Conn, line string) tea.Cmd {
	return func() tea.Msg {
		if _, err := conn.Write([]byte(line + "\n")); err != nil {
			return serverErrMsg{err}
		}
		return nil
	}
}