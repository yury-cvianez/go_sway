package proxy

import (
	"fmt"
	"net/http"
	"net/http/httputil"
)

func GoServer() error {

	destiny, error := OpenInternalRequest()
	if error != nil {
		return fmt.Errorf("Error retrieving the referral server: %w", error)
	}

	proxy := httputil.NewSingleHostReverseProxy(destiny)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		proxy.ServeHTTP(w, r)
	})
	fmt.Println("Proxy listening port :3000")

	if err := http.ListenAndServe(":3000", proxy); err != nil {
		return fmt.Errorf("Error starting proxy: %w", err)
	}

	return nil
}
