package back1

import (
	"fmt"
	"net/http"
)

func identityHandler(w http.ResponseWriter, r *http.Request) {

	fmt.Fprint(w, "I am backend1")
}

func Server() {

	http.HandleFunc("/", identityHandler)
	fmt.Println("Start server in port 5216")

	if error := http.ListenAndServe(":5216", nil); error != nil {
		fmt.Errorf("Error while starting server in port 5216: ", error)
	}
}
