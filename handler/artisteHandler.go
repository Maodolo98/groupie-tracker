package handler

import (
	"fmt"
	g "gp/getters"
	"html/template"
	"net/http"
	"strconv"
)

func ArtisteHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	fmt.Println(id)
	location := g.GetLocation("https://groupietrackers.herokuapp.com/api/locations/" + id)
	concert := g.GetDate("https://groupietrackers.herokuapp.com/api/dates/" + id)
	relation := g.GetRelation("https://groupietrackers.herokuapp.com/api/relation/" + id)
	/* fmt.Println("xxxx")
	fmt.Println(id) */
	/* 	data := struct {
	   		Artists   []Artist
	   		Locations Location
	   		Dates     Date
	   		Relations []Relation
	   	}{
	   		Artists:   artists,
	   		Locations: location,
	   		Dates:     concert,
	   		/* Relations: relations, */
	Id, _ := strconv.Atoi(id)
	detail := map[string]interface{}{
		"infos":     objetMap["Artistes"][Id-1],
		"Locations": location,
		"Concerts":  concert,
		"Relations": relation,
	}

	tmpl, err := template.ParseFiles("./templeteHtml/artist.html")

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Affichez les données des artistes dans la réponse HTML
	if err := tmpl.Execute(w, detail); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
