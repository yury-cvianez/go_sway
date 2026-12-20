package checker

import (
	"fmt"
	"go_away/src/backends"
	"net/http"
	"slices"
	"sync/atomic"
	"time"
)

type ProxyHealth string

const (
	Healthy   ProxyHealth = "healthy"
	Unhealthy ProxyHealth = "unhealthy"
)

type ProxyHealthState struct {
	Threshold int64
	Status    ProxyHealth
	Count     atomic.Int64
}

var HealthState = map[backends.ProxyState]*ProxyHealthState{
	backends.Alive: {
		Threshold: 2,
		Status:    Healthy,
	},
	backends.Dead: {
		Threshold: 2,
		Status:    Unhealthy,
	},
	backends.Pending: {
		Threshold: 3,
		Status:    Unhealthy,
	},
}

func HealthEndpoint() {

	proxies := backends.ProxiesPointer.Load()
	client := http.Client{Timeout: 8 * time.Second}

	proxiesUpdated := make(backends.ProxiesList, len(*proxies))
	copy(proxiesUpdated, *proxies)

	state := backends.Pending

	for i, p := range proxiesUpdated {
		fmt.Printf("Checking health in : %s\n", p.Name)

		resp, err := client.Get(p.Url.String() + "/health")

		if err != nil || resp.StatusCode != 200 {
			state = backends.Dead
		} else {
			state = backends.Alive
		}

		resp.Body.Close()

		proxiesUpdated[i].State = state

		HealthState[state].Count.Add(1)

		ManageBlocks(p.Url, state)

		if HealthState[state].Count.Load() >= HealthState[state].Threshold {
			HealthState[state].Count.Store(0)
		}

	}

	proxiesUpdated = slices.DeleteFunc(proxiesUpdated, func(p backends.Proxies) bool {
		return slices.ContainsFunc(*ProxiesBlockPointer.Load(), func(b ProxiesBlock) bool {
			return p.Url.String() == b.Url.String()
		})
	})
	backends.ProxiesPointer.Store(&proxiesUpdated)
}
