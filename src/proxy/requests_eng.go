package proxy

import (
	"fmt"
	"go_away/src/choice"
	"net/url"
)

func OpenInternalRequest() (*url.URL, error) {

	proxys, error := choice.Availables()
	if error != nil {
		return nil, fmt.Errorf("Error internal request for servers available: %w", error)
	}

	if len(proxys) == 0 {
		return nil, fmt.Errorf("No servers available")
	}

	server := choice.Chosen(proxys)
	return &server.Url, nil
}
