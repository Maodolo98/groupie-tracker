package getters

import (
	"encoding/json"
	"fmt"
	"os"
)

func GetRelation(relationURL string) Relation {
	relationData, err := fetchData(relationURL)
	if err != nil {
		fmt.Println("Erreur lors de la récupération des locations :", err)
		os.Exit(0)
	}

	// Traitez les données des artistes
	var relations Relation
	if err := json.Unmarshal(relationData, &relations); err != nil {
		fmt.Println("Erreur lors du décodage JSON des locations :", err)
		os.Exit(0)
	}
	return relations
}
