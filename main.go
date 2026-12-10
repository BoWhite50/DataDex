package main

import (
	"fmt"
	"net/http"

	"smash-datadex/api"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello DataDex")

	// Test temporaire : les données viennent de la mémoire, pas de l'API.
	fighters, err := api.Fighters()
	if err != nil {
		fmt.Fprintln(w, "Erreur :", err)
		return
	}
	stages, _ := api.Stages()
	items, _ := api.Items()

	fmt.Fprintln(w, "Fighters :", len(fighters)) // attendu : 86
	fmt.Fprintln(w, "Stages :", len(stages))     // attendu : 115
	fmt.Fprintln(w, "Items :", len(items))       // attendu : 87
}

func main() {
	http.HandleFunc("/", homeHandler)
	// charge le cashe
	if err := api.LoadAll(); err != nil {
		fmt.Println("Attention, API indisponible au démarrage :", err)
	}

	fmt.Println("Serveur sur http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Erreur lors du démarrage du serveur :", err)
	}
}
