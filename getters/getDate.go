package getters

import (
	"encoding/json"
	"fmt"
	"os"
	m "gp/structure"
)

func GetDate(datesURL string) m.Date {
	datesData, err := FetchData(datesURL)
	if err != nil {
		fmt.Println("Erreur lors de la récupération des dates :", err)
		os.Exit(0)
	}

	// Traitez les données des artistes
	var dates m.Date
	if err := json.Unmarshal(datesData, &dates); err != nil {
		fmt.Println("Erreur lors du décodage JSON des dates :", err)
		os.Exit(0)
	}
	return dates
}
