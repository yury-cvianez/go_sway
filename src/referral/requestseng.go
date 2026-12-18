package referral

import (
	"fmt"
	"go_away/src/backends"
	"go_away/src/machine"
	"net/url"
)

func OpenInternalRequest(machine *machine.TicketMachine) (url.URL, error) {

	proxiesPtr := backends.ProxysPointer.Load()
	proxies := *proxiesPtr

	index := machine.Chosen(len(proxies))
	server := proxies[index]
	fmt.Printf(" --- Server: %s\n", server.Name)

	return server.Url, nil
}
