package checker

import (
	"fmt"
	"go_away/src/backends"
	"net/http"
)

func healthEndpoint() {

	proxies := backends.ProxysPointer.Load()

	proxiesUpdated := make(backends.ListProxies, len(*proxies))
	copy(proxiesUpdated, *proxies)

	for i, p := range proxiesUpdated {
		fmt.Printf("Checking health in : %s\n", p.Name)

		resp, err := http.Get(p.Url.String())
		if err != nil || resp.StatusCode != 200 {
			proxiesUpdated[i].Status = backends.Dead
			continue
		}

		proxiesUpdated[i].Status = backends.Alive

		resp.Body.Close()
	}

	backends.ProxysPointer.Store(&proxiesUpdated)
}
