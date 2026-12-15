package pkg

import (
	"fmt"
	"net"
	"strings"
	"time"
)

var COMMANDS = strings.Join([]string{
	"CONNECT", "SHOW", "CHAT", "LOOK", "MOVE",
	"TAKE", "DROP", "TALK", "ATTACK", "STATUS",
	"QUEST", "QUESTS", "INVENTORY", "WHO",
	"GROUP CREATE", "GROUP INVITE", "GROUP JOIN", "GROUP LEAVE",
	"QUIT",
}, "\n") + "\n"

func ConnectWithBackoff(addr string, maxRetries int) (net.Conn, error) {
	delay := 500 * time.Millisecond
	maxDelay := 10 * time.Second

	for i := 1; i <= maxRetries; i++ {
		conn, err := net.DialTimeout("tcp", addr, 3*time.Second)
		if err == nil {
			return conn, nil
		}

		fmt.Printf("Tentative %d/%d échouée : %v\n", i, maxRetries, err)
		time.Sleep(delay)

		delay *= 2 // backoff exponentiel
		if delay > maxDelay {
			delay = maxDelay
		}
	}
	return nil, fmt.Errorf("Impossible to join server %s after %d atempt", addr, maxRetries)
}
