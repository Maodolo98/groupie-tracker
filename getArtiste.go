package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func GetArtiste(artistsURL string) []Artist {
	artistsData, err := fetchData(artistsURL)
	if err != nil {
		fmt.Println("Erreur lors de la récupération des artistes :", err)
		os.Exit(0)
	}

	// Traitez les données des artistes
	var artists []Artist
	if err := json.Unmarshal(artistsData, &artists); err != nil {
		fmt.Println("Erreur lors du décodage JSON des artistes :", err)
		os.Exit(0)
	}
	return artists
}
