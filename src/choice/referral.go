package choice

import "fmt"

func Chosen() (Proxys, error) {

	proxys, error := ServersOn()
	if error != nil {
		return Proxys{}, error
	}

	if len(proxys) == 0 {
		return Proxys{}, fmt.Errorf("No servers available")
	}

	server := proxys[0]
	fmt.Println("Chosen Server", server.Name)

	return server, nil
}
