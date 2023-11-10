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

type Location struct {
	// Définissez les champs de la structure Location
	Id             int                 `json:"id"`
	Loc []string `json:"locations"`
}

type Date struct {
	// Définissez les champs de la structure Date
	Id             int                 `json:"id"`
	Dat []string `json:"dates"`
}

type Relation struct {
	// Définissez les champs de la structure Relation
	Id             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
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

	// Endpoint pour obtenir les locations depuis l'API
	locationsURL := "https://groupietrackers.herokuapp.com/api/locations"
	locationsData, err := fetchData(locationsURL)
	if err != nil {
		fmt.Println("Erreur lors de la récupération des locations :", err)
		return
	}
	// Traitez les données des locations
	var locations []Location
	if err := json.Unmarshal(locationsData, &locations); err != nil {
		fmt.Println("Erreur lors du décodage JSON des locations :", err)
		return
	}

	// Endpoint pour obtenir les dates depuis l'API
	datesURL := "https://groupietrackers.herokuapp.com/api/dates"
	datesData, err := fetchData(datesURL)
	if err != nil {
		fmt.Println("Erreur lors de la récupération des dates :", err)
		return
	}

	// Traitez les données des dates
	var dates []Date
	if err := json.Unmarshal(datesData, &dates); err != nil {
		fmt.Println("Erreur lors du décodage JSON des dates :", err)
		return
	}

	// Endpoint pour obtenir les relations depuis l'API
	relationURL := "https://groupietrackers.herokuapp.com/api/relation"
	relationData, err := fetchData(relationURL)
	if err != nil {
		fmt.Println("Erreur lors de la récupération des relations :", err)
		return
	}

	// Traitez les données des relations
	var relations []Relation
	if err := json.Unmarshal(relationData, &relations); err != nil {
		fmt.Println("Erreur lors du décodage JSON des relations :", err)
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
