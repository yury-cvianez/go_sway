package backs

import (
	"fmt"
	"net/http"
)

func identityHandler(w http.ResponseWriter, r *http.Request) {

	fmt.Fprint(w, "I am backend1")
}

func Server() error {

	http.HandleFunc("/", identityHandler)
	fmt.Println("Start server in port 5216")

	if error := http.ListenAndServe(":5216", nil); error != nil {
		return fmt.Errorf("Error while starting server in port 5216: %w", error)
	}

	return nil
}
