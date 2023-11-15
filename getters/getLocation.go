package getters

import (
	"encoding/json"
	"fmt"
	"os"
)

func GetLocation(locationsURL string) Location {
	locationsData, err := fetchData(locationsURL)
	if err != nil {
		fmt.Println("Erreur lors de la récupération des locations :", err)
		os.Exit(0)
	}

	// Traitez les données des artistes
	var locations Location
	if err := json.Unmarshal(locationsData, &locations); err != nil {
		fmt.Println("Erreur lors du décodage JSON des locations :", err)
		os.Exit(0)
	}
	return locations
}
