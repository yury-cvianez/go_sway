package main

import (
	"context"
	"go_away/src/backends"
	"go_away/src/checker"
	"go_away/src/machine"
	"go_away/src/proxy"
	"log"
	"time"
)

func main() {

	var catalog backends.Catalog

	// initially fills in the proxies
	if error := catalog.GetServersCatalog(); error != nil {
		log.Fatalf("Internal error when listing configured servers in the catalog: %v", error)
	}
	checker.HealthEndpoint()

	// Perform checks periodically
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	checker.AsyncChecker(ctx, 25*time.Second)

	serverMachine := &machine.TicketMachine{}
	if error := proxy.GoServer(serverMachine); error != nil {
		log.Fatal(error)
	}

}
