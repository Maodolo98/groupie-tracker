package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
)

func ArtisteHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	fmt.Println(id)
	location := GetLocation("https://groupietrackers.herokuapp.com/api/locations/" + id)
	concert := GetDate("https://groupietrackers.herokuapp.com/api/dates/" + id)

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
	var objetMap map[string][]Artist
	detail := map[string]interface{}{
		"Artits":    objetMap["Artistes"][Id-1],
		"Locations": location,
		"Concert":   concert,
	}

	//fmt.Println(detail)
	tmpl, err := template.ParseFiles("./artist.html")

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
