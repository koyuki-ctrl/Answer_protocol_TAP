package server

import (
	"net"
)

type Player struct {
	Username  string
	Conn      net.Conn
	RoomID    string
	Inventory []string
	HP        int
	MaxHP     int
}