package checker

import (
	"fmt"
	"go_away/src/backends"
	"net/http"
	"slices"
	"sync"
	"time"
)

type ProxyHealthCounter struct {
	Count int64
	State backends.ProxyHealth
}

var (
	healthMu       sync.Mutex
	HealthCounters = make(map[string]ProxyHealthCounter)
)

type ProxyHealthState struct {
	Threshold int64
	State     backends.ProxyHealth
}

var SetThreshold = map[backends.ProxyHealth]*ProxyHealthState{
	backends.Healthy:   {Threshold: 2},
	backends.Unhealthy: {Threshold: 2},
}

func CheckHealth() {

	proxiesAll := backends.GetProxiesList()
	proxiesAvailable := backends.GetProxiesAvailableList()

	client := http.Client{Timeout: 8 * time.Second}

	healthMu.Lock()
	defer healthMu.Unlock()

	for i, p := range proxiesAll {
		fmt.Printf("\nChecking health in : %s\n", p.Name)

		state := backends.Unhealthy
		url := p.Url.String()

		resp, err := client.Get(url + "/health")
		if err == nil {
			if resp.StatusCode == http.StatusOK {
				state = backends.Healthy
			}
			resp.Body.Close()
		}

		counter := HealthCounters[url]

		if state != counter.State {
			counter.State = state
			counter.Count = 1
		} else {
			counter.Count++
		}

		threshold := SetThreshold[state].Threshold
		if counter.Count >= threshold {
			counter.Count = 0
		}

		HealthCounters[url] = counter

		exists := slices.ContainsFunc(proxiesAvailable, func(b backends.ProxiesAvailable) bool {
			return b.Url.String() == url
		})

		if exists {
			index := slices.IndexFunc(proxiesAvailable, func(b backends.ProxiesAvailable) bool {
				return b.Url.String() == url
			})

			if index >= 0 {
				if counter.Count == 0 {
					proxiesAvailable[index].State = state
				}
			}
		} else {
			proxiesAvailable = append(proxiesAvailable, backends.ProxiesAvailable{
				Url:   p.Url,
				State: state,
			})
		}

	}

	fmt.Printf("\nAvailables: %v\n", proxiesAvailable)
	backends.ProxiesAvailablePointer.Store(&proxiesAvailable)
}
