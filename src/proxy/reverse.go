package proxy

import (
	"fmt"
	"go_away/src/choice"
	"net/http"
	"net/http/httputil"
)

func GoServer() {

	destiny, error := choice.Chosen()
	if error != nil {
		fmt.Println(error)
	}

	fmt.Println("Starting server", destiny.Name)
	proxy := httputil.NewSingleHostReverseProxy(&destiny.Url)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		proxy.ServeHTTP(w, r)
	})
	fmt.Println("Proxy listening port :3000")

	if err := http.ListenAndServe(":3000", proxy); err != nil {
		fmt.Printf("Error starting proxy: %v\n", err)
	}

}
