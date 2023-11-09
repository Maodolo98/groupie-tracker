package main

import (
	"encoding/json"
	"fmt"
	"html/template"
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

func HomePageHandler(w http.ResponseWriter, r *http.Request) {
	// Endpoint pour obtenir les artistes depuis l'API
	artistsURL := "https://groupietrackers.herokuapp.com/api/artists"
	artistsData, err := fetchData(artistsURL)
	if err != nil {
		fmt.Println("Erreur lors de la récupération des artistes :", err)
		return
	}

	// Traitez les données des artistes
	var artists []Artist
	if err := json.Unmarshal(artistsData, &artists); err != nil {
		fmt.Println("Erreur lors du décodage JSON des artistes :", err)
		return
	}
	// Utilisez un modèle HTML pour afficher les données des artistes
	tmpl, err := template.ParseFiles("./index.html")

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Affichez les données des artistes dans la réponse HTML
	if err := tmpl.Execute(w, artists); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
