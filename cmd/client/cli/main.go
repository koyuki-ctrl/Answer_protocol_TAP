package main

import (
	"fmt"
	"os"
	"tap/cmd/client/cli/pkg"
	"tap/shared"

	tea "charm.land/bubbletea/v2"
)

const banner = `
      _                                                                                         _                                   __ 
     /.\      _ ___      ____      _    _      ____     _ ___       _ ___     _ ___    ____    FJ_      ____      ____      ____    LJ 
    //_\\    J '__ J    F ___J    FJ .. L]    F __ J   J '__ ",    J '__ J   J '__ ", F __ J  J  _|    F __ J    F ___J.   F __ J   FJ 
   / ___ \   | |__| |  | '----_  | |/  \| |  | _____J  | |__|-J    | |--| |  | |__|-J| |--| | | |-'   | |--| |  | |---LJ  | |--| | J  L
  / L___J \  F L  J J  )-____  L F   /\   J  F L___--. F L  ` + "`" + `-'    F L__J J  F L  ` + "`" + `-'F L__J J F |__-. F L__J J  F L___--. F L__J J J  L
 J__L   J__LJ__L  J__LJ\______/FJ\__//\\__/LJ\______/FJ__L        J  _____/LJ__L    J\______/F\_____/J\______/FJ\______/FJ\______/FJ__L
 |__L   J__||__L  J__| J______F  \__/  \__/  J______F |__L        |_J_____F |__L     J______F J_____F J______F  J______F  J______F |__|
                                                                  L_J                                                                  `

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
