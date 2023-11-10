package main

import (
	"fmt"
	"net/http"
)

func main() {

	// Configuration du serveur HTTP
	http.HandleFunc("/", HomePageHandler)
	
	// Démarrer le serveur sur le port 8080
	fmt.Println("Serveur en cours d'exécution sur le port 8080...")
	fmt.Println("http://localhost:8080")

	http.ListenAndServe(":8080", nil)
}
