package choice

import "fmt"

func availables() ([]Proxys, error) {

	proxys, error := ServersOn()
	if error != nil {
		return nil, fmt.Errorf("Error retrieving available servers: %w", error)
	}

	if len(proxys) == 0 {
		return nil, fmt.Errorf("No servers available")
	}

	return proxys, nil

}

func chosen(proxys_availables []Proxys) Proxys {

	var dispenser TicketDispenser

	serverIndex := dispenser.GerPassword(int64(len(proxys_availables)))
	server := proxys_availables[serverIndex]

	fmt.Printf("Chosen Server %d:%s", serverIndex, server.Name)

	return server
}

func OpenInternalRequest() (string, error) {

	proxys, error := availables()
	if error != nil {
		return "", fmt.Errorf("Error internal request for servers available: %w", error)
	}

	if len(proxys) == 0 {
		return "", fmt.Errorf("No servers available")
	}

	server := chosen(proxys)
	return server.Url.String(), nil
}
