package main

import (
	"go_away/src/backends"
	"go_away/src/machine"
	"go_away/src/proxy"
	"log"
)

func main() {

	var catalog backends.Catalog

	// initially fills in the proxies
	if error := catalog.GetServersCatalog(); error != nil {
		log.Fatalf("Internal error when listing configured servers in the catalog: %v", error)
	}

	serverMachine := &machine.TicketMachine{}

	if error := proxy.GoServer(serverMachine); error != nil {
		log.Fatal(error)
	}

}
