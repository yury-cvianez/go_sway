package main

import (
	"go_away/min_servers/backs"
	"log"
)

func main() {

	if error := backs.Server(); error != nil {
		log.Fatal(error)
	}
}
