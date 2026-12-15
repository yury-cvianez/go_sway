package choice

import (
	"fmt"
	"go_away/src/back_list"
	"net/url"
)

type Proxys struct {
	Name string
	Url  url.URL
}

func ServersOn() ([]Proxys, error) {

	var catalog back_list.Servers

	servers, error := catalog.GetServer()
	if error != nil {
		return nil, fmt.Errorf("Error listing servers: %w", error)
	}

	var urls []Proxys
	for _, s := range servers {
		serveUrl := url.URL{
			Scheme: "http",
			Host:   fmt.Sprintf("%s:%d", s.Host, s.Port),
		}
		urls = append(urls, Proxys{
			Name: s.Name,
			Url:  serveUrl,
		})
	}

	return urls, nil
}
