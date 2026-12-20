package referral

import (
	"fmt"
	"go_away/src/backends"
	"go_away/src/machine"
	"net/url"
	"slices"
)

func OpenInternalRequest(machine *machine.TicketMachine) (url.URL, error) {

	proxies := backends.GetProxiesAvailableList()
	fmt.Printf("Proxies Available: %v\n", proxies)

	proxiesRead := make(backends.ProxiesAvailableList, len(proxies))
	copy(proxiesRead, proxies)

	proxiesAlive := slices.DeleteFunc(proxiesRead, func(p backends.ProxiesAvailable) bool {
		return p.State != backends.Healthy
	})
	if len(proxiesAlive) == 0 {
		return url.URL{}, fmt.Errorf("No live proxies: %v", proxiesAlive)
	}

	index := machine.Chosen(len(proxiesAlive))
	server := proxiesAlive[index]
	fmt.Printf(" --- Server: %s\n", server.Name)

	return server.Url, nil
}
