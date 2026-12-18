package main

import (
	"go_away/src/backends"
	"go_away/src/machine"
	"go_away/src/proxy"
	"log"
)

func main() {

	serverMachine := &machine.TicketMachine{}

	proxys, error := backends.Availables()
	if error != nil {
		log.Fatalf("Error internal request for servers available: %w", error)
	}

	if error := proxy.GoServer(serverMachine, proxys); error != nil {
		log.Fatal(error)
	}

}
