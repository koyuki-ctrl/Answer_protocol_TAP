package main

import (
	"log"
	"net"
)

func main() {
	listner, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatalf("%v\n", err)
	}
	defer listner.Close()

	for {
		conn, err := listner.Accept()
		if err != nil {
			log.Fatalf("%v\n", err)
		}
		conn.Write([]byte("OK hello proto=1\n"))
	}
}
