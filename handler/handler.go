package handler

import (
	t "gp/getters"
	"html/template"
	"net/http"
	m "gp/structure"
)

var objetMap map[string][]m.Artist

func HomePageHandler(w http.ResponseWriter, r *http.Request) {
	// Endpoint pour obtenir les artistes depuis l'API
	artists := t.GetArtiste("https://groupietrackers.herokuapp.com/api/artists")
	// Utilisez un modèle HTML pour afficher les données des artistes
	tmpl, err := template.ParseFiles("./templeteHtml/index.html")

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	objetMap = map[string][]m.Artist{
		"Artistes": artists,
	}
	// Affichez les données des artistes dans la réponse HTML
	if err := tmpl.Execute(w, objetMap); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
