package pkg

import (
	"fmt"
	"net"
	"tap/shared"
)

func (s *Server) sendError(conn net.Conn, code int, message string) {
	resp := shared.Response{Success: false, Code: code, Message: message}
	fmt.Fprint(conn, shared.FormatResponse(&resp))
}

func (s *Server) sendOK(conn net.Conn, message string) {
	resp := shared.Response{Success: true, Message: message}
	fmt.Fprint(conn, shared.FormatResponse(&resp))
}

func (s *Server) sendJSON(conn net.Conn, data any) {
	resp := shared.Response{Success: true, Data: data}
	fmt.Fprint(conn, shared.FormatResponse(&resp))
}
