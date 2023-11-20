package getters

import (
	"encoding/json"
	"fmt"
	"os"
	m "gp/structure"
)

func GetRelation(relationURL string) m.Relation {
	relationData, err := FetchData(relationURL)
	if err != nil {
		fmt.Println("Erreur lors de la récupération des ralations :", err)
		os.Exit(0)
	}

	// Traitez les données des artistes
	var relations m.Relation
	if err := json.Unmarshal(relationData, &relations); err != nil {
		fmt.Println("Erreur lors du décodage JSON des relations :", err)
		os.Exit(0)
	}
	return relations
}
