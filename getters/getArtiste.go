package getters

import (
	"encoding/json"
	"fmt"
	m "gp/structure"
	"os"
)

func GetArtiste(artistsURL string) []m.Artist {
	artistsData, err := FetchData(artistsURL)
	if err != nil {
		fmt.Println("Erreur lors de la récupérationssssss des artistes :", err)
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
