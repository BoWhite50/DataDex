package main

import (
	"fmt"
	"net/http"

	"smash-datadex/api"
	"smash-datadex/services"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fighters, err := api.Fighters()
	if err != nil {
		fmt.Fprintln(w, "Erreur :", err)
		return
	}

	// Test temporaire de la recherche (FT1).
	// Essaie : http://localhost:8080/?q=mario  puis  ?q=zelda  puis  ?q=xyz
	query := r.URL.Query().Get("q") // lit le paramètre "q" dans l'URL
	results := services.SearchFighters(fighters, query)
	results = services.FilterBySeries(results, r.URL.Query().Get("serie"))
	results = services.FilterByAvailability(results, r.URL.Query().Get("dispo"))
	results = services.FilterByGame(results, r.URL.Query().Get("jeu"))

	fmt.Fprintf(w, "Recherche %q : %d résultat(s)\n\n", query, len(results))
	if len(results) == 0 {
		fmt.Fprintln(w, "Aucun personnage trouvé.")
	}
	for _, f := range results {
		fmt.Fprintln(w, "-", f.Name, "("+f.Series+")")
	}
}

func main() {
	http.HandleFunc("/", homeHandler)
	if err := api.LoadAll(); err != nil {
		fmt.Println("Attention, API indisponible au démarrage :", err)
	}

	fmt.Println("Serveur sur http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Erreur lors du démarrage du serveur :", err)
	}
}
