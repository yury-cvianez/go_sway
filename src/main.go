package main

import (
	"go_away/src/machine"
	"go_away/src/proxy"
	"log"
)

func main() {

	serverMachine := &machine.TicketMachine{}
	if error := proxy.GoServer(serverMachine); error != nil {
		log.Fatal(error)
	}

}
