package main

import (
	"html/template"
	"net/http"
)

type Artist struct {
	Id           int      `json:"id"`
	Name         string   `json:"name"`
	Image        string   `json:"image"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
	Members      []string `json:"members"`
}

type Location struct {
	// Définissez les champs de la structure Location
	Id        int      `json:"id"`
	Locations []string `json:"locations"`
}

type Date struct {
	// Définissez les champs de la structure Date
	Id    int      `json:"id"`
	Dates []string `json:"dates"`
}

type Relation struct {
	// Définissez les champs de la structure Relation
	Id             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}

func HomePageHandler(w http.ResponseWriter, r *http.Request) {
	// Endpoint pour obtenir les artistes depuis l'API
	artists := GetArtiste("https://groupietrackers.herokuapp.com/api/artists")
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
