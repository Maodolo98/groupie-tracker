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
	artists := GetArtiste("https://groupietrackers.herokuapp.com/api/artists")
	Id, _ := strconv.Atoi(id)
	/* fmt.Println("xxxx")
	fmt.Println(id) */
	detail := map[string]interface{}{
		"infos":     artists[Id-1],
		"Locations": location,
		"Concert":   concert,
	}
	//fmt.Println(detail)
	tmpl, err := template.ParseFiles("./index.html")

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
