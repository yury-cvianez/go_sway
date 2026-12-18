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

	// error := godotenv.Load()
	// if error != nil {
	// 	return ServerIdentity{}, fmt.Errorf("Error reading env file: %w", error)
	// }

	_ = godotenv.Load()

	id := os.Getenv("BACKEND_ID")

	portServer := os.Getenv("PORT" + id)
	nameServer := os.Getenv("NAMEID" + id)

	idServer := ServerIdentity{
		Port: portServer,
		Name: nameServer,
	}

	return idServer, nil
}

func identityHandler(server ServerIdentity) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		fmt.Fprintf(w, "I am %v", server.Name)
	}
}

func healthHandler() http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "OK")
	}
}

func Server() error {

	idServer, error := idLocal()
	if error != nil {
		return fmt.Errorf("Error .env server: %w", error)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/identity", identityHandler(idServer))
	mux.HandleFunc("/health", healthHandler())

	addr := fmt.Sprintf(":%v", idServer.Port)
	fmt.Printf("Start server in port %s\n", addr)

	if error := http.ListenAndServe(addr, mux); error != nil {
		return fmt.Errorf("Error while starting server: %w", error)
	}

	return nil
}
