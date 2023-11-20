package handler

import (
	"fmt"
	g "gp/getters"
	s "gp/structure"
	"html/template"
	"net/http"
	"strconv"
)

func ArtisteHandler(w http.ResponseWriter, r *http.Request) {
	d := s.Data{}
	id := r.URL.Query().Get("id")
	fmt.Println(id)
	location, err1 := g.GetLocation("https://groupietrackers.herokuapp.com/api/locations/" + id)
	if err1 != nil {
		d.ErrorNum = 500
		d.ErrorText = "internal server error   location"
		w.WriteHeader(500)
		ErrorHandler(w, r, d)
		return
	}
	concert, err2 := g.GetDate("https://groupietrackers.herokuapp.com/api/dates/" + id)
	if err2 != nil {
		d.ErrorNum = 500
		d.ErrorText = "internal server error concert"
		w.WriteHeader(500)
		ErrorHandler(w, r, d)
		return
	}
	relation, err3 := g.GetRelation("https://groupietrackers.herokuapp.com/api/relation/" + id)
	if err3 != nil {
		d.ErrorNum = 500
		d.ErrorText = "internal server error relation"
		w.WriteHeader(500)
		ErrorHandler(w, r, d)
		return
	}
	Id, _ := strconv.Atoi(id)
	detail := map[string]interface{}{
		"infos":     objetMap["Artistes"][Id-1],
		"Locations": location,
		"Concerts":  concert,
		"Relations": relation,
	}

	tmpl, err := template.ParseFiles("./templeteHtml/artist.html")

	if err != nil {
		d.ErrorNum = 500
		d.ErrorText = "internal server error"
		w.WriteHeader(500)
		ErrorHandler(w, r, d)
		return
	}

	// Affichez les données des artistes dans la réponse HTML
	if err := tmpl.Execute(w, detail); err != nil {
		d.ErrorNum = 500
		d.ErrorText = "internal server error"
		w.WriteHeader(500)
		ErrorHandler(w, r, d)
		//http.Error(w, "Erreur lors de l'écriture de la réponse", http.StatusInternalServerError)
		return
	}
}
