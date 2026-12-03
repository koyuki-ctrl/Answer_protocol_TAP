package main

import (
	"log"
	"tap/cmd/server/pkg"
	"tap/shared"
)

func main() {
	srv, err := server.NewServer(shared.PORT)
	if err != nil {
		log.Fatalf("ERR Failed to start server: %v", err)
	}
	srv.Start()
}
