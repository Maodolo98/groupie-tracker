package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func GetDate(datesURL string) []Date {
	datesData, err := fetchData(datesURL)
	if err != nil {
		fmt.Println("Erreur lors de la récupération des artistes :", err)
		os.Exit(0)
	}

	// Traitez les données des artistes
	var dates []Date
	if err := json.Unmarshal(datesData, &dates); err != nil {
		fmt.Println("Erreur lors du décodage JSON des artistes :", err)
		os.Exit(0)
	}
	return dates
}
