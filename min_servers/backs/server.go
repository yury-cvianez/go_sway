package backs

import (
	"fmt"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

type ServerIdentity struct {
	Port string
	Name string
}

func idLocal() (ServerIdentity, error) {

	error := godotenv.Load()
	if error != nil {
		return ServerIdentity{}, fmt.Errorf("Error reading env file: %w", error)
	}

	portServer := os.Getenv("PORT")
	nameServer := os.Getenv("NAMEID")

	idServer := ServerIdentity{
		Port: portServer,
		Name: nameServer,
	}

	return idServer, nil
}

func identityHandler(w http.ResponseWriter, r *http.Request) {

	idServer, error := idLocal()
	if error != nil {
		http.Error(w, "Error retrieving server identity", http.StatusInternalServerError)
		return
	}

	fmt.Fprintf(w, "I am %v", idServer.Name)
}

func Server() error {

	idServer, error := idLocal()
	if error != nil {
		return fmt.Errorf("Error .env server: %w", error)
	}

	http.HandleFunc("/", identityHandler)
	addr := fmt.Sprintf(":%v", idServer.Port)
	fmt.Println("Start server in port %s\n", addr)

	if error := http.ListenAndServe(addr, nil); error != nil {
		return fmt.Errorf("Error while starting server: %w", error)
	}

	return nil
}
