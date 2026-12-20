package referral

import (
	"errors"
	"fmt"
	"go_away/src/backends"
	"go_away/src/machine"
	"net/url"
)

var ErrNoProxyAvailable = errors.New("no proxy available in request URL")

func OpenInternalRequest(machine *machine.TicketMachine) (url.URL, error) {

	proxies := backends.GetProxiesAvailableList()
	fmt.Printf("Proxies Available: %v\n", proxies)

	if len(proxies) == 0 {
		return url.URL{}, ErrNoProxyAvailable
	}

	index := machine.Chosen(len(proxies))
	server := proxies[index]
	fmt.Printf(" --- Server: %s\n", server.Name)

	return server.Url, nil
}
