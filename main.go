package main

import (
	"fmt"
	"net/http"

	"smash-datadex/api"
	"smash-datadex/models"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello DataDex")

	var characters []models.Character

	err := api.FetchJSON(api.BaseURL+"/characters", characters)

	if err != nil {
		fmt.Fprintln(w, "Erreur :", err)
		return
	}

	fmt.Fprintln(w, "Nombre de personnages :", len(characters))
	fmt.Fprintln(w, "Premier personnage :", characters[0].DisplayName)
	return
}

func main() {
	http.HandleFunc("/", homeHandler)

	fmt.Println("Serveur sur http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Erreur lors du démarrage du serveur :", err)
	}
}
