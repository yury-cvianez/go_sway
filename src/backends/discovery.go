package backends

import (
	"fmt"
	"net/url"
)

type Proxys struct {
	Name string
	Url  url.URL
}

func _serversOn() ([]Proxys, error) {

	var catalog Servers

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

func Availables() ([]Proxys, error) {

	proxys, error := _serversOn()
	if error != nil {
		return nil, fmt.Errorf("Error retrieving available servers: %w", error)
	}

	if len(proxys) == 0 {
		return nil, fmt.Errorf("No servers available")
	}

	return proxys, nil

}
