package pkg

import (
	"log"
	"net"
	"sync"
)

type Server struct {
	Listener     net.Listener
	Player       map[string]*Player
	PlayerMutex  sync.RWMutex
	connToPlayer map[net.Conn]*Player
	World        *World
}

func NewServer(port string) (*Server, error) {
	listner, err := net.Listen("tcp", port)
	if err != nil {
		return nil, err
	}
	return &Server{
		Listener:     listner,
		Player:       make(map[string]*Player),
		connToPlayer: make(map[net.Conn]*Player),
		World:        NewWorld(),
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
