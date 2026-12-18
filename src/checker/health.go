package checker

import (
	"fmt"
	"go_away/src/backends"
	"net/http"
	"time"
)

func HealthEndpoint() {

	proxies := backends.ProxysPointer.Load()
	client := http.Client{
		Timeout: 8 * time.Second,
	}

	proxiesUpdated := make(backends.ListProxies, len(*proxies))
	copy(proxiesUpdated, *proxies)

	for i, p := range proxiesUpdated {
		fmt.Printf("Checking health in : %s\n", p.Name)

		resp, err := client.Get(p.Url.String() + "/health")
		if err != nil || resp.StatusCode != 200 {
			proxiesUpdated[i].Status = backends.Dead
			resp.Body.Close()

			continue
		}

		proxiesUpdated[i].Status = backends.Alive

		resp.Body.Close()
	}

	backends.ProxysPointer.Store(&proxiesUpdated)
}
