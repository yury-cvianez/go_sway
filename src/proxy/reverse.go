package proxy

import (
	"fmt"
	"net/http"
	"net/http/httputil"
)

func GoServer() error {

	proxy := &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {

			destiny, error := OpenInternalRequest()
			if error != nil {
				return
			}

			r.In.URL.Scheme = destiny.Scheme
			r.In.URL.Host = destiny.Host
			r.In.Host = destiny.Host
		},
	}

	fmt.Println("\nProxy listening port :3000")

	if err := http.ListenAndServe(":3000", proxy); err != nil {
		return fmt.Errorf("Error starting proxy: %w", err)
	}

	return nil
}
