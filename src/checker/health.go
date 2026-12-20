package checker

import (
	"fmt"
	"go_away/src/backends"
	"net/http"
	"slices"
	"sync"
	"time"
)

type ProxyHealth string

const (
	Healthy   ProxyHealth = "healthy"
	Unhealthy ProxyHealth = "unhealthy"
)

type ProxyHealthCounter struct {
	Count int64
	State backends.ProxyState
}

var (
	healthMu       sync.Mutex
	HealthCounters = make(map[string]ProxyHealthCounter)
)

type ProxyHealthState struct {
	Threshold int64
	Status    ProxyHealth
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
	blocks := SignBlocks()

	proxiesUpdated := make(backends.ProxiesList, len(*proxies))
	copy(proxiesUpdated, *proxies)

	for i, p := range proxiesUpdated {
		fmt.Printf("Checking health in : %s\n", p.Name)

		resp, err := client.Get(p.Url.String() + "/health")

		state := backends.Dead

		if err == nil {
			if resp.StatusCode == http.StatusOK {
				state = backends.Alive
			}
			resp.Body.Close()
		}

		healthMu.Lock()

		proxiesUpdated[i].State = state

		threshold := HealthState[state].Threshold
		key := p.Url.String()

		counter := HealthCounters[key]
		if counter.Count >= threshold {
			counter.Count = 0
			SetBlocks(p.Url, state, blocks)
		}

		if counter.State != state {
			counter.State = state
			counter.Count = 1
		} else {
			counter.Count++
		}

		HealthCounters[key] = counter

		healthMu.Unlock()
	}

	proxiesUpdated = slices.DeleteFunc(proxiesUpdated, func(p backends.Proxies) bool {
		return slices.ContainsFunc(blocks, func(b ProxiesBlock) bool {
			return p.Url.String() == b.Url.String()
		})
	})
	backends.ProxiesAvailablePointer.Store(&proxiesUpdated)
}
