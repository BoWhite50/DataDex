package main

import (
	"fmt"
	"net/http"

	"smash-datadex/api"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello DataDex")

	// Test temporaire des 3 endpoints
	fighters, err := api.GetAllFighters()
	if err != nil {
		fmt.Fprintln(w, "Erreur fighters :", err)
		return
	}
	stages, err := api.GetAllStages()
	if err != nil {
		fmt.Fprintln(w, "Erreur stages :", err)
		return
	}
	items, err := api.GetAllItems()
	if err != nil {
		fmt.Fprintln(w, "Erreur items :", err)
		return
	}

	fmt.Fprintln(w, "Fighters :", len(fighters)) // attendu : 86
	fmt.Fprintln(w, "Stages :", len(stages))     // attendu : 115
	fmt.Fprintln(w, "Items :", len(items))       // attendu : 87
}

func main() {
	http.HandleFunc("/", homeHandler)

	fmt.Println("Serveur sur http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Erreur lors du démarrage du serveur :", err)
	}
}
