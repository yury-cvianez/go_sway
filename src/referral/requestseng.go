package referral

import (
	"fmt"
	"go_away/src/backends"
	"go_away/src/machine"
	"net/url"
)

func OpenInternalRequest(machine *machine.TicketMachine) (url.URL, error) {

	proxys, error := backends.Availables()
	if error != nil {
		return url.URL{}, fmt.Errorf("Error internal request for servers available: %w", error)
	}

	if len(proxys) == 0 {
		return url.URL{}, fmt.Errorf("No servers available")
	}

	index := machine.Chosen(len(proxys))
	server := proxys[index]
	fmt.Printf(" --- Server: %s\n", server.Name)

	return server.Url, nil
}
