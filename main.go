package main

import (
	"fmt"
	"html/template"
	"net/http"
	"smash-datadex/api"
	"smash-datadex/services"
	"strconv"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fighters, err := api.Fighters()
	if err != nil {
		fmt.Fprintln(w, "Erreur :", err)
		return
	}

	q := r.URL.Query().Get("q")
	serie := r.URL.Query().Get("serie")
	dispo := r.URL.Query().Get("dispo")
	jeu := r.URL.Query().Get("jeu")
	fighters = services.FilterFighters(fighters, q, serie, dispo, jeu)

	numPage, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || numPage < 1 {
		numPage = 1
	}

	data := make(map[string]any)

	taillePage := 9
	total := len(fighters)

	totalPages := total / taillePage
	if total%taillePage != 0 {
		totalPages++
	}

	numPage = min(numPage, max(1, totalPages))

	debut := (numPage - 1) * taillePage
	fin := min(debut+taillePage, total)

	data["Fighters"] = fighters[debut:fin]
	data["current_page"] = numPage
	data["past_page"] = numPage - 1
	data["next_page"] = numPage + 1
	data["has_previous"] = numPage > 1
	data["has_next"] = numPage < totalPages
	data["Total"] = total
	data["Q"] = q
	data["Serie"] = serie
	data["Dispo"] = dispo
	data["Jeu"] = jeu
	page, err := template.ParseFiles("templates/home.html", "templates/layout.html")
	if err != nil {
		panic(err)
	}

	page.ExecuteTemplate(w, "home.html", data)

}
func main() {
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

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
