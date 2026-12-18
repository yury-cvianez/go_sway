package backends

import (
	"fmt"
	"net/url"
)

type Proxys struct {
	Name string
	Url  url.URL
}

func Availables() ([]Proxys, error) {

	var catalog Catalog

	proxys, error := catalog.GetServersCatalog()
	if error != nil {
		return nil, fmt.Errorf("Error retrieving available servers: %w", error)
	}

	if len(proxys) == 0 {
		return nil, fmt.Errorf("No servers available")
	}

	return proxys, nil

}
