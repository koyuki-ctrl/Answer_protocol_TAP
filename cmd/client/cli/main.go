package main

import (
	"fmt"
	"os"
	"tap/cmd/client/cli/pkg"
	"tap/shared"

	tea "charm.land/bubbletea/v2"
)

const banner = "Answer Protocol"

func main() {
	fmt.Println(banner)
	conn, err := pkg.ConnectWithBackoff(shared.PORT, 30)

	if err != nil {
		fmt.Println(err)
		return
	} else {
		p := tea.NewProgram(pkg.New(conn))
		if _, err := p.Run(); err != nil {
			fmt.Printf("Alas, there's been an error: %v", err)
			os.Exit(1)
		}
	}
	defer conn.Close()
}
