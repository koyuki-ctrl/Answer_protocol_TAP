package pkg

import (
	"fmt"
	"log"
	"net"
	"strings"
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

func (s *Server) sendEvent(conn net.Conn, eventType, subType, data string) {
	evt := shared.Event{Type: eventType, SubType: subType, Data: data}
	fmt.Fprint(conn, shared.FormatEvent(&evt))
}

func (s *Server) tryRegisterPlayer(name string, conn net.Conn) bool {
	s.PlayerMutex.Lock()
	defer s.PlayerMutex.Unlock()

	if _, exists := s.Player[name]; exists {
		return false
	}
	log.Printf("INFO Player %s Connected\n", name)
	player := &Player{
		Username:  name,
		Conn:      conn,
		RoomID:    "loc.square",
		Inventory: []string{},
		HP:        100,
		MaxHP:     100,
	}

	s.Player[name] = player
	s.connToPlayer[conn] = player
	return true
}

func (s *Server) unregisterPlayer(conn net.Conn) (string, string) {
	s.PlayerMutex.Lock()
	defer s.PlayerMutex.Unlock()

	p, ok := s.connToPlayer[conn]
	if !ok {
		return "", ""
	}
	delete(s.Player, p.Username)
	delete(s.connToPlayer, conn)
	return p.Username, p.RoomID
}

func isValidItem(item *shared.Item) bool {
	if item == nil || len(strings.TrimSpace(item.Name)) == 0 {
		return false
	}
	return true
}

func FormatTake(all *shared.Items, item *shared.Item) string {
	return fmt.Sprintf("OK taken=%s", item.Name)
}

func Remove[T comparable](l []T, item T) []T {
	out := make([]T, 0)
	for _, element := range l {
		if element != item {
			out = append(out, element)
		}
	}
	return out
}
