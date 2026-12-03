package main

import (
	"log"
	"tap/shared"
)

func main() {
	server, err := shared.NewServer(shared.PORT)
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
	server.Start()
}
