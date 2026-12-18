package checker

import (
	"fmt"
	"go_away/src/backends"
	"net/http"
)

func healthEndpoint() {

	proxies := backends.ProxysPointer.Load()

	for _, p := range *proxies {
		fmt.Printf("Checking health in : %s", p.Name)
		resp, err := http.Get(p.Url.String())
		if err != nil {

		}
	}
}
