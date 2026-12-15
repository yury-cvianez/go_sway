package main

import (
	"go_away/min_servers/back1"
	"log"
)

func main() {

	if error := back1.Server(); error != nil {
		log.Fatal(error)
	}
}
