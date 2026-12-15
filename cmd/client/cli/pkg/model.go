package pkg

import (
	"bufio"
	"net"

	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
)

type Model struct {
	wterm   int
	hterm   int
	error   string
	input   textinput.Model
	history []string
	vp      viewport.Model
	conn    net.Conn
	reader  *bufio.Reader
}

func New(conn net.Conn) Model {
	ti := textinput.New()
	ti.Prompt = "> "
	ti.Placeholder = "Enter your COMMAND / Ctrl+c to exit Program."
	ti.Focus()

	vp := viewport.New()
	vp.SoftWrap = true

	m := Model{
		input:  ti,
		vp:     vp,
		conn:   conn,
		reader: bufio.NewReader(conn),
	}

	return m
}
