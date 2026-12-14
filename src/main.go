package main

import (
	"fmt"
	"go_away/src/back_list"
)

func main() {

	var catalog back_list.Servers

	servers, err := catalog.GetServer()
	if err != nil {
		fmt.Println(err)
	}

	for _, s := range servers {
		fmt.Println(s)
	}

}
