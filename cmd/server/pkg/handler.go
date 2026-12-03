package pkg

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
	"tap/shared"
)

func (s *Server) clientHandler(conn net.Conn) {
	defer conn.Close()

	conn.Write([]byte("OK hello proto=1\n"))

	scanner := bufio.NewScanner(conn)

	for scanner.Scan() {
		line := scanner.Text()
		cmd, err := shared.ParseCommand(line)
		if err != nil {
			continue
		}
		s.handleCommand(conn, cmd)
	}

	if err := scanner.Err(); err != nil {
		log.Printf("Scanner ERROR: %v\n", err)
	}
}

func (s *Server) handleCommand(conn net.Conn, cmd *shared.Command) {
	switch cmd.Name {
	case "CONNECT":
		s.handleConnect(conn, cmd)
	case "LOOK":
		s.handleLook(conn)
	default:
		log.Println("WARN COMMAND NOT FOUND")
		fmt.Fprintln(conn, "COMMAND NOT FOUND")
	}
}

func (s *Server) handleConnect(conn net.Conn, cmd *shared.Command) {
	if len(cmd.Args) < 1 {
		resp := shared.Response{
			Success: false,
			Code:    shared.ErrConnectionFailed,
			Message: "CONNECTION_FAILED",
		}
		fmt.Fprint(conn, shared.FormatResponse(&resp))
		log.Printf("WARN CONNECTION_FAILED\n")
		return
	}

	usernames := cmd.Args[:]

	var filtered_username []string
	for _, username := range usernames {
		username = strings.TrimSpace(username)
		if username != "" {
			filtered_username = append(filtered_username, username)
		}
	}

	if len(filtered_username) < 1 || len(filtered_username) > 20 {
		resp := shared.Response{
			Success: false,
			Code:    shared.ErrConnectionFailed,
			Message: "CONNECTION_FAILED",
		}
		fmt.Fprint(conn, shared.FormatResponse(&resp))
		log.Printf("WARN CONNECTION_FAILED\n")
		return
	}

	if _, exists := s.Player[filtered_username[0]]; exists {
		resp := shared.Response{
			Success: false,
			Code:    shared.ErrNameInUse,
			Message: "NAME_IN_USE",
		}
		fmt.Fprint(conn, shared.FormatResponse(&resp))
		log.Printf("WARN Player %s already exist\n", filtered_username[0])
		return
	}

	log.Printf("INFO Player %s Connected\n", filtered_username[0])

	player := &Player{
		Username:  filtered_username[0],
		Conn:      conn,
		RoomID:    "loc.square",
		Inventory: []string{},
		HP:        100,
		MaxHP:     100,
	}

	s.Player[filtered_username[0]] = player
	s.connToPlayer[conn] = player

	resp := shared.Response{
		Success: true,
		Message: "connected",
	}
	fmt.Fprint(conn, shared.FormatResponse(&resp))
}

func (s *Server) handleLook(conn net.Conn) {

	player, exists := s.connToPlayer[conn]

	if !exists {
		resp := shared.Response{
			Success: false,
			Code:    shared.ErrConnectionFailed,
			Message: "CONNECTION FAILED",
		}
		fmt.Fprint(conn, shared.FormatResponse(&resp))
		log.Printf("WARN CONNECTION_FAILED\n")
		return
	}

	room, exists := s.World.Rooms[player.RoomID]
	if !exists {
		resp := shared.Response{
			Success: false,
			Code:    shared.ErrConnectionFailed,
			Message: "CONNECTION FAILED",
		}
		fmt.Fprint(conn, shared.FormatResponse(&resp))
		log.Printf("WARN ROOM_NOT_FOUND\n")
		return
	}

	playersInRoom := []string{}
	for _, p := range s.Player {
		if p.RoomID == player.RoomID {
			playersInRoom = append(playersInRoom, p.Username)
		}
	}

	lookData := map[string]any{
		"room": map[string]any{
			"id":          room.ID,
			"name":        room.Name,
			"description": room.Description,
			"exits":       room.Exits,
		},
		"players": playersInRoom,
		"items":   room.Items,
		"npcs":    room.NPCs,
	}

	resp := shared.Response{
		Success: true,
		Data:    lookData,
	}
	fmt.Fprint(conn, shared.FormatResponse(&resp))
	log.Printf("INFO Player %s call INFO\n", player.Username)
}
