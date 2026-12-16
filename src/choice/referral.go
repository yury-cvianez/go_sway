package choice

import "fmt"

func Availables() ([]Proxys, error) {

	proxys, error := ServersOn()
	if error != nil {
		return nil, fmt.Errorf("Error retrieving available servers: %w", error)
	}

	if len(proxys) == 0 {
		return nil, fmt.Errorf("No servers available")
	}

	return proxys, nil

}

func Chosen(proxys_availables []Proxys) Proxys {

	var dispenser TicketDispenser

	serverIndex := dispenser.GerPassword(int64(len(proxys_availables)))
	server := proxys_availables[serverIndex]

	fmt.Printf("\nChosen Server %d: %s ", serverIndex, server.Name)

	return server
}
