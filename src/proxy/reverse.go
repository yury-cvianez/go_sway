package proxy

import (
	"encoding/json"
	"fmt"
	"log"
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

		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {

			log.Printf("Proxy error in %s - %s: %v", r.Method, r.URL.Path, err)

			status := http.StatusInternalServerError
			msg := fmt.Sprintf("Backend service unavailable: %s", err)

			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(status)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
		},
	}

	fmt.Println("\nProxy listening port :3000")

	if err := http.ListenAndServe(":3000", proxy); err != nil {
		return fmt.Errorf("Error starting proxy: %w", err)
	}

	return nil
}
