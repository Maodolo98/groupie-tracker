package getters

import (
	"encoding/json"
	"fmt"
	m "gp/handler"
	"os"
)

func GetArtiste(artistsURL string) []m.Artist {
	artistsData, err := fetchData(artistsURL)
	if err != nil {
		fmt.Println("Erreur lors de la récupération des artistes :", err)
		os.Exit(0)
	}

	// Traitez les données des artistes
	var artists []m.Artist
	if err := json.Unmarshal(artistsData, &artists); err != nil {
		fmt.Println("Erreur lors du décodage JSON des artistes :", err)
		os.Exit(0)
	}
	return artists
}
