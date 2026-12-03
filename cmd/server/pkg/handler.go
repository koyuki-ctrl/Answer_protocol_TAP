package pkg

import (
	"bufio"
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
	case "MOVE":
		s.handleMove(conn, cmd)
	case "QUIT":
		s.handleQuit(conn)
	default:
		log.Println("WARN COMMAND NOT FOUND")
		s.sendError(conn, shared.ErrConnectionFailed, "CONNECTION_FAILED")
	}
}

func (s *Server) handleConnect(conn net.Conn, cmd *shared.Command) {
	if len(cmd.Args) < 1 {
		s.sendError(conn, shared.ErrConnectionFailed, "CONNECTION_FAILED")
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
		s.sendError(conn, shared.ErrConnectionFailed, "CONNECTION_FAILED")
		log.Printf("WARN CONNECTION_FAILED\n")
		return
	}

	if _, exists := s.Player[filtered_username[0]]; exists {
		s.sendError(conn, shared.ErrNameInUse, "NAME_IN_USE")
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

	s.sendOK(conn, "connected")
}

func (s *Server) handleLook(conn net.Conn) {

	player, exists := s.connToPlayer[conn]

	if !exists {
		s.sendError(conn, shared.ErrConnectionFailed, "CONNECTION_FAILED")
		log.Printf("WARN CONNECTION_FAILED\n")
		return
	}

	room, exists := s.World.Rooms[player.RoomID]
	if !exists {
		s.sendError(conn, shared.ErrConnectionFailed, "CONNECTION_FAILED")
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

	s.sendJSON(conn, lookData)
	log.Printf("INFO Player %s call INFO\n", player.Username)
}

func (s *Server) handleMove(conn net.Conn, cmd *shared.Command) {
	player, ok := s.connToPlayer[conn]
	if !ok {
		s.sendError(conn, shared.ErrConnectionFailed, "CONNECTION_FAILED")
		return
	}

	if len(cmd.Args) < 1 {
		s.sendError(conn, shared.ErrNoExit, "NO_EXIT")
		log.Printf("WARN NO_EXIT\n")
		return
	}

	direction := cmd.Args[:]
	var filtred_direction []string

	for _, dir := range direction {
		dir = strings.TrimSpace(dir)
		if dir != "" {
			filtred_direction = append(filtred_direction, dir)
		}
	}

	currentRoom, ok := s.World.Rooms[player.RoomID]
	if !ok {
		s.sendError(conn, shared.ErrConnectionFailed, "CONNECTION_FAILED")
		log.Printf("ERR: player %s in unknown room %q", player.Username, player.RoomID)
		return
	}

	destID, ok := currentRoom.Exits[filtred_direction[0]]
	if !ok {
		s.sendError(conn, shared.ErrNoExit, "NO_EXIT")
		return
	}

	if _, ok := s.World.Rooms[destID]; !ok {
		log.Printf("ERR: exit %q of %s points to unknown room %q", direction, currentRoom.ID, destID)
		s.sendError(conn, shared.ErrNoExit, "NO_EXIT")
		return
	}

	oldRoomID := player.RoomID
	player.RoomID = destID

	log.Printf("INFO: %s moved %s: %s -> %s", player.Username, direction, oldRoomID, destID)

	s.sendOK(conn, "room="+destID)
}

func (s *Server) handleQuit(conn net.Conn) {
	var username string
	for name, p := range s.Player {
		if p.Conn == conn {
			username = name
			break
		}
	}

	s.sendOK(conn, "bye")

	

	if username != "" {
		delete(s.Player, username)
		log.Printf("INFO: %s quit the game", username)
	}

	// 4. TODO tâche 35 : broadcast EVT ROOM PRESENCE LEAVE
	// aux autres joueurs de la room
}
