package main

import (
	"fmt"
	"io"
	"net/http"
)

type Artist struct {
	Id         int      `json:"id"`
	Name       string   `json:"name"`
	Image      string   `json:"image"`
	Started    int      `json:"creationDate"`
	FirstAlbum string   `json:"firstAlbum"`
	Members    []string `json:"members"`
}

func main() {

	// Configuration du serveur HTTP
	http.HandleFunc("/", HomePageHandler)
	// Démarrer le serveur sur le port 8080
	http.ListenAndServe(":8080", nil)
}

func fetchData(url string) ([]byte, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("La requête a échoué avec le statut : %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return data, nil
}
