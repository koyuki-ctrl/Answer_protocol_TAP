package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"tap/shared"
)

func main() {
	listner, err := net.Listen("tcp", shared.PORT)
	if err != nil {
		log.Fatalf("%v\n", err)
	}
	defer listner.Close()

	for {
		conn, err := listner.Accept()
		if err != nil {
			log.Fatalf("%v\n", err)
			continue
		}
		conn.Write([]byte("OK hello proto=1\n"))
		clientHandler(conn)
	}

}

func clientHandler(conn net.Conn) {
	defer conn.Close()

	scanner := bufio.NewScanner(conn)

	for scanner.Scan() {
		line := scanner.Text()
		cmd, err := shared.ParseCommand(line)
		if err != nil {
			resp := shared.Response{
				Success: false,
				Code:    900,
				Message: "CONNECTION_FAILED",
			}
			fmt.Fprint(conn, shared.FormatResponse(&resp))
			continue
		}

		if cmd.Name != "CONNECT" {
			resp := shared.Response{
				Success: false,
				Code:    900,
				Message: "CONNECTION_FAILED",
			}
			fmt.Fprint(conn, shared.FormatResponse(&resp))
			continue
		}

		resp := shared.Response{
			Success: true,
			Message: "connected",
		}
		fmt.Fprint(conn, shared.FormatResponse(&resp))
	}

	if err := scanner.Err(); err != nil {
		log.Printf("Scanner ERROR: %v\n", err)
	}
}
