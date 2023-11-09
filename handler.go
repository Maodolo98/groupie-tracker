package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
)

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
	tmpl, err := template.New("artistTemplate").Parse(`
		<!DOCTYPE html>
		<html>
		<head>
			<title>Liste des Artistes</title>
		</head>
		<body>
			<h1>Liste des Artistes</h1>
			<ul>
			{{range .}}
				<li>
					<h2>{{.Name}}</h2>
					<img src="{{.Image}}" alt="{{.Name}}"/>
					<p>ID : {{.Id}}</p>
					<p>Année de début : {{.Started}}</p>
					<p>Premier album : {{.FirstAlbum}}</p>
					<p>Membres : {{range .Members}}{{.}}, {{end}}</p>
				</li>
			{{end}}
			</ul>
		</body>
		</html>
	`)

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
