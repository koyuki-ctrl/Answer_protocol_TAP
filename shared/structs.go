package shared

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
)

const (
	PORT string = ":8080"
)

type Command struct {
	Name string
	Args []string
}

type Response struct {
	Success bool
	Code    int
	Message string
	Data    any
}

type Event struct {
	Type    string
	SubType string
	Data    string
}

type Player struct {
	Username  string
	Conn      net.Conn
	RoomID    string
	Inventory []string
	HP        int
	MaxHP     int
}

type Server struct {
	Listener net.Listener
	Player   map[string]*Player
}

func NewServer(port string) (*Server, error) {
	listner, err := net.Listen("tcp", port)
	if err != nil {
		return nil, err
	}
	return &Server{
		Listener: listner,
		Player:   make(map[string]*Player),
	}, nil
}

func (s *Server) Start() {
	log.Printf("INFO Server listening on %s\n", s.Listener.Addr())
	for {
		conn, err := s.Listener.Accept()
		if err != nil {
			log.Fatalf("Accept error: %v", err)
			continue
		}
		go s.clientHandler(conn)
	}
}

func (s *Server) clientHandler(conn net.Conn) {
	defer conn.Close()

	conn.Write([]byte("OK hello proto=1\n"))

	scanner := bufio.NewScanner(conn)

	for scanner.Scan() {
		line := scanner.Text()
		cmd, err := ParseCommand(line)
		if err != nil {
			continue
		}
		s.handleCommand(conn, cmd)
	}

	if err := scanner.Err(); err != nil {
		log.Printf("Scanner ERROR: %v\n", err)
	}
}

func (s *Server) handleCommand(conn net.Conn, cmd *Command) {
	switch cmd.Name {
	case "CONNECT":
		s.handleConnect(conn, cmd)
	default:
		log.Println("WARN COMMAND NOT FOUND")
		fmt.Fprintln(conn, "COMMAND NOT FOUND")
	}
}

func (s *Server) handleConnect(conn net.Conn, cmd *Command) {
	if len(cmd.Args) < 1 {
		resp := Response{
			Success: false,
			Code:    ErrConnectionFailed,
			Message: "CONNECTION_FAILED",
		}
		fmt.Fprint(conn, FormatResponse(&resp))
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
		resp := Response{
			Success: false,
			Code:    ErrConnectionFailed,
			Message: "CONNECTION_FAILED",
		}
		fmt.Fprint(conn, FormatResponse(&resp))
		log.Printf("WARN CONNECTION_FAILED\n")
		return
	}

	if _, exists := s.Player[filtered_username[0]]; exists {
		resp := Response{
			Success: false,
			Code:    ErrNameInUse,
			Message: "NAME_IN_USE",
		}
		fmt.Fprint(conn, FormatResponse(&resp))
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

	resp := Response{
		Success: true,
		Message: "connected",
	}
	fmt.Fprint(conn, FormatResponse(&resp))
}
