// getters.go
package getters

import (
	s "gp/structure"
	"os"
	"strings"
)

var objetMap map[string][]s.Artist

// Importez les packages nécessaires

func PerformSearch(query string) ([]s.SearchResult, error) {
	var searchResults []s.SearchResult

	// Supposons que vos données soient stockées dans une variable globale appelée "objetMap"

	// Recherche dans les noms d'artistes
	artists, err := GetArtiste("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		os.Exit(0)
	}
	for _, artist := range artists {
		if containsIgnoreCase(artist.Name, query) {
			searchResults = append(searchResults, s.SearchResult{Name: artist.Name, Image: artist.Image, CreationDate: artist.CreationDate, FirstAlbum: artist.FirstAlbum, Members: artist.Members})
		}

		// Ajoutez d'autres logiques de recherche pour les membres, emplacements, etc.
		// for _, member := range artist.Members {
		// 	if containsIgnoreCase(member, query) {
		// 		searchResults = append(searchResults, s.SearchResult{Name: member, Type: "Membre"})
		// 	}
		// }
	}

	// Ajoutez d'autres logiques de recherche pour les emplacements, dates, etc.

	return searchResults, nil
}

func containsIgnoreCase(s, query string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(query))
}
