package main

import (
	"go_away/src/proxy"
	"log"
)

func main() {

	if error := proxy.GoServer(); error != nil {
		log.Fatal(error)
	}

}
