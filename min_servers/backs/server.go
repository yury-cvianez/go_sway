package backs

import (
	"fmt"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func idLocal() (map[string]any, error) {

	error := godotenv.Load()
	if error != nil {
		return nil, fmt.Errorf("Error reading env file: %w", error)
	}

	portServer := os.Getenv("PORT")
	nameServer := os.Getenv("NAMEID")

	idServer := map[string]any{
		"port": portServer,
		"name": nameServer,
	}

	return idServer, nil
}

func identityHandler(w http.ResponseWriter, r *http.Request) {

	idServer, error := idLocal()
	if error != nil {
		http.Error(w, "Error retrieving server identity", http.StatusInternalServerError)
		return
	}

	name, ok := idServer["name"]
	if !ok {
		http.Error(w, "Error retrieving name server", http.StatusInternalServerError)
		return
	}
	fmt.Fprint(w, "I am %s", name)
}

func Server() error {

	idServer, error := idLocal()
	if error != nil {
		return fmt.Errorf("Error .env server: %w", error)
	}

	port, ok := idServer["port"]
	if !ok {
		return fmt.Errorf("Error retrieving port")
	}

	http.HandleFunc("/", identityHandler)
	fmt.Println("Start server in port %s", port)

	if error := http.ListenAndServe(":5216", nil); error != nil {
		return fmt.Errorf("Error while starting server in port 5216: %w", error)
	}

	return nil
}
