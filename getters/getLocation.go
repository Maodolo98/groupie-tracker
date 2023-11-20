package getters

import (
	"encoding/json"
	"fmt"
	"os"
	m "gp/structure"
)

func GetLocation(locationsURL string) m.Location {
	locationsData, err := FetchData(locationsURL)
	if err != nil {
		fmt.Println("Erreur lors de la récupération des locations :", err)
		os.Exit(0)
	}

	// Traitez les données des artistes
	var locations m.Location
	if err := json.Unmarshal(locationsData, &locations); err != nil {
		fmt.Println("Erreur lors du décodage JSON des locations :", err)
		os.Exit(0)
	}
	return locations
}
