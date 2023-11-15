package main

import (
	t "gp/getters"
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

var objetMap map[string][]Artist

func HomePageHandler(w http.ResponseWriter, r *http.Request) {
	// Endpoint pour obtenir les artistes depuis l'API
	artists := t.GetArtiste("https://groupietrackers.herokuapp.com/api/artists")
	// Utilisez un modèle HTML pour afficher les données des artistes
	tmpl, err := template.ParseFiles("./templeteHtml/index.html")

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	objetMap = map[string][]Artist{
		"Artistes": artists,
	}
	// Affichez les données des artistes dans la réponse HTML
	if err := tmpl.Execute(w, objetMap); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
