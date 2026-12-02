package main

import (
	"fmt"
	"log"
	"tap/shared"
)

func main(){
	v, err := shared.ParseCommand("MOVE north south")
	if err != nil{
		log.Fatalln(err)
	}
	fmt.Printf("commands test %v\n", v)

	res := shared.Response{
		Success: true,
		Code: 201,
		Message: "NAME_IN_USE",
		Data: "connected",
	}

	format_resp := shared.FormatResponse(&res)
	fmt.Println(format_resp)
}