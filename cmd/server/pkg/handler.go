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
	case "MOVE":
		s.handleMove(conn, cmd)
	case "QUIT":
		s.handleQuit(conn)
	case "TAKE":
		s.handleTake(conn, cmd)
	case "INVENTORY":
		s.handleInventory(conn)
	case "DROP":
		s.handleDrop(conn, cmd)
	case "WHO":
		s.handleWho(conn)
	default:
		log.Println("ERROR COMMAND NOT FOUND")
		s.sendError(conn, shared.ErrConnectionFailed, "CONNECTION_FAILED")
	}
}

func (s *Server) handleConnect(conn net.Conn, cmd *shared.Command) {
	if len(cmd.Args) < 1 {
		s.sendError(conn, shared.ErrConnectionFailed, "CONNECTION_FAILED")
		log.Printf("ERROR CONNECTION_FAILED\n")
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

	if !s.tryRegisterPlayer(filtered_username[0], conn) {
		s.sendError(conn, shared.ErrNameInUse, "NAME_IN_USE")
		log.Printf("WARN NAME_IN_USE")
		return
	}

	s.sendOK(conn, "connected")
}

func (s *Server) handleLook(conn net.Conn) {

	s.PlayerMutex.RLock()
	player, exists := s.connToPlayer[conn]
	s.PlayerMutex.RUnlock()

	if !exists {
		s.sendError(conn, shared.ErrConnectionFailed, "CONNECTION_FAILED")
		log.Printf("ERROR CONNECTION_FAILED\n")
		return
	}

	room, exists := s.World.Rooms[player.RoomID]
	if !exists {
		s.sendError(conn, shared.ErrConnectionFailed, "CONNECTION_FAILED")
		log.Printf("ERROR ROOM_NOT_FOUND\n")
		return
	}

	playersInRoom := []string{}

	s.PlayerMutex.RLock()
	for _, p := range s.Player {
		if p.RoomID == player.RoomID {
			playersInRoom = append(playersInRoom, p.Username)
		}
	}
	s.PlayerMutex.RUnlock()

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
	s.PlayerMutex.RLock()
	player, ok := s.connToPlayer[conn]
	s.PlayerMutex.RUnlock()

	if !ok {
		s.sendError(conn, shared.ErrConnectionFailed, "CONNECTION_FAILED")
		return
	}

	if len(cmd.Args) < 1 {
		s.sendError(conn, shared.ErrNoExit, "NO_EXIT")
		log.Printf("ERROR NO_EXIT\n")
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

	if len(filtred_direction) <= 0 {
		s.sendError(conn, shared.ErrNoExit, "NO_EXIT")
		log.Printf("ERR NO_EXIT")
		return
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

	s.PlayerMutex.Lock()
	oldRoomID := player.RoomID
	player.RoomID = destID
	s.PlayerMutex.Unlock()

	log.Printf("INFO: %s moved %s: %s -> %s", player.Username, direction, oldRoomID, destID)

	s.PlayerMutex.RLock()
	leaveTarget := make([]*Player, 0)
	enterTarget := make([]*Player, 0)
	for _, p := range s.Player {
		if p.Username == player.Username {
			continue
		}
		if p.RoomID == oldRoomID {
			leaveTarget = append(leaveTarget, p)
		}
		if p.RoomID == destID {
			enterTarget = append(enterTarget, p)
		}
	}
	s.PlayerMutex.RUnlock()

	s.sendOK(conn, "room="+destID)
	for _, target := range leaveTarget {
		s.sendEvent(target.Conn, "ROOM", "PRESENCE LEAVE", player.Username)
	}
	for _, target := range enterTarget {
		s.sendEvent(target.Conn, "ROOM", "PRESENCE ENTER", player.Username)
	}
}

func (s *Server) handleQuit(conn net.Conn) {
	username, oldRoomID := s.unregisterPlayer(conn)

	if username == "" {
		s.sendError(conn, shared.ErrConnectionFailed, "CONNECTION_FAILED")
		log.Printf("ERROR CONNECTION_FAILED\n")
		return
	}

	// 1. Répondre au quitteur (hors verrou)
	s.sendOK(conn, "bye")
	log.Printf("INFO: %s quit the game", username)

	// 2. Collecter les autres joueurs de la room (RLock court)
	s.PlayerMutex.RLock()
	leaveTarget := make([]*Player, 0)
	for _, p := range s.Player {
		if p.RoomID == oldRoomID {
			leaveTarget = append(leaveTarget, p)
		}
	}
	s.PlayerMutex.RUnlock()

	// 3. Broadcaster (hors verrou)
	for _, target := range leaveTarget {
		s.sendEvent(target.Conn, "ROOM", "PRESENCE LEAVE", username)
	}
}

func (s *Server) handleTake(conn net.Conn, cmd *shared.Command) {
	s.PlayerMutex.RLock()
	player, ok := s.connToPlayer[conn]
	s.PlayerMutex.RUnlock()

	if !ok {
		s.sendError(conn, shared.ErrConnectionFailed, "CONNECTION_FAILED")
		return
	}

	// 1. Extraire et valider l'argument
	if len(cmd.Args) < 1 {
		s.sendError(conn, shared.ErrItemNotFound, "ITEM_NOT_FOUND")
		return
	}

	itm := cmd.Args[:]
	var filtered_item []string

	for _, itm := range itm {
		itm = strings.TrimSpace(itm)
		if itm != "" {
			filtered_item = append(filtered_item, itm)
		}
	}
	if filtered_item[0] == "" {
		s.sendError(conn, shared.ErrItemNotFound, "ITEM_NOT_FOUND")
		return
	}
	name := filtered_item[0]
	// 2. Trouver la room du joueur
	room, ok := s.World.Rooms[player.RoomID]
	if !ok {
		s.sendError(conn, shared.ErrConnectionFailed, "CONNECTION_FAILED")
		return
	}

	// 3. Chercher l'item dans la room (par ID ou par Name)
	itemID := ""
	for _, id := range room.Items {
		itm, exists := s.World.Items.Type[id]
		if !exists {
			continue
		}
		if strings.EqualFold(itm.Name, name) || id == name {
			itemID = id
			break
		}
	}

	if itemID == "" {
		s.sendError(conn, shared.ErrItemNotFound, "ITEM_NOT_FOUND")
		log.Printf("WARN: %s tried to take %q (not in room %s)", player.Username, name, room.ID)
		return
	}

	item := s.World.Items.Type[itemID]

	// 4. Vérifier que l'item est prenable
	if !isValidItem(item) || !item.Obtainable {
		s.sendError(conn, shared.ErrItemNotFound, "ITEM_NOT_FOUND")
		return
	}

	// 5. Retirer l'item de la room (une seule occurrence)
	s.PlayerMutex.Lock()
	for i, id := range room.Items {
		if id == itemID {
			room.Items = append(room.Items[:i], room.Items[i+1:]...)
			break
		}
	}
	// 6. Ajouter à l'inventaire du joueur
	player.Inventory = append(player.Inventory, itemID)
	s.PlayerMutex.Unlock()

	// 7. Répondre
	s.sendOK(conn, fmt.Sprintf("taken=%s", item.Id))
	log.Printf("INFO: %s took %s (%s) from %s", player.Username, item.Name, itemID, room.ID)
}

func (s *Server) handleInventory(conn net.Conn) {
	s.PlayerMutex.RLock()
	player, exists := s.connToPlayer[conn]
	s.PlayerMutex.RUnlock()

	if !exists {
		s.sendError(conn, shared.ErrConnectionFailed, "CONNECTION_FAILED")
		log.Printf("ERROR CONNECTION_FAILED\n")
		return
	}

	iventory := player.Inventory
	s.sendJSON(conn, iventory)
	log.Printf("INFO Player %s Check Invetory:%s\n", player.Username, iventory)
}

func (s *Server) handleDrop(conn net.Conn, cmd *shared.Command) {
	s.PlayerMutex.RLock()
	player, ok := s.connToPlayer[conn]
	s.PlayerMutex.RUnlock()

	if !ok {
		s.sendError(conn, shared.ErrConnectionFailed, "CONNECTION_FAILED")
		return
	}

	// 1. Récupérer l'argument
	if len(cmd.Args) < 1 {
		s.sendError(conn, shared.ErrItemNotFound, "ITEM_NOT_FOUND")
		return
	}

	itm := cmd.Args[:]
	var filtered_item []string

	for _, itm := range itm {
		itm = strings.TrimSpace(itm)
		if itm != "" {
			filtered_item = append(filtered_item, itm)
		}
	}
	if filtered_item[0] == "" {
		s.sendError(conn, shared.ErrItemNotFound, "ITEM_NOT_FOUND")
		return
	}
	name := filtered_item[0]

	// 2. Room actuelle du joueur
	room, ok := s.World.Rooms[player.RoomID]
	if !ok {
		s.sendError(conn, shared.ErrConnectionFailed, "CONNECTION_FAILED")
		return
	}

	// 3. Chercher l'item dans l'inventaire (par ID ou par Name)
	s.PlayerMutex.Lock()
	defer s.PlayerMutex.Unlock()

	itemID := ""
	for _, id := range player.Inventory {
		itm, exists := s.World.Items.Type[id]
		if !exists {
			continue
		}
		if strings.EqualFold(itm.Name, name) || id == name {
			itemID = id
			break
		}
	}

	if itemID == "" {
		s.sendError(conn, shared.ErrItemNotFound, "ITEM_NOT_FOUND")
		log.Printf("WARN: %s tried to drop %q (not in inventory)", player.Username, name)
		return
	}

	// 4. Retirer de l'inventaire
	for i, id := range player.Inventory {
		if id == itemID {
			player.Inventory = append(player.Inventory[:i], player.Inventory[i+1:]...)
			break
		}
	}

	// 5. Remettre dans la room ✅
	room.Items = append(room.Items, itemID)

	// 6. Répondre
	s.sendOK(conn, fmt.Sprintf("dropped=%s\n", s.World.Items.Type[itemID].Name))
	log.Printf("INFO: %s dropped %s (%s) in %s", player.Username, name, itemID, room.ID)
}

func (s *Server) handleWho(conn net.Conn) {
	s.PlayerMutex.RLock()
	defer s.PlayerMutex.RUnlock()
	playerLen := len(s.Player)
	s.sendOK(conn, fmt.Sprintf("players=%d", playerLen))
	log.Printf("INFO Player number are:%d", playerLen)
}
