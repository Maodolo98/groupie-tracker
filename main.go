package main

import (
	"fmt"
	g "gp/getters"
	h "gp/handler"
	"net/http"
)

func main() {

	// Configuration du serveur HTTP
	http.HandleFunc("/", h.HomePageHandler)
	artists, err := g.GetArtiste("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		return
	}
	for _, artiste := range artists {
		http.HandleFunc("/"+artiste.Name, h.ArtisteHandler)
	}
	// Démarrer le serveur sur le port 8080
	fmt.Println("Serveur en cours d'exécution sur le port 8080...")
	fmt.Println("http://localhost:8080")

	http.ListenAndServe(":8080", nil)
}
