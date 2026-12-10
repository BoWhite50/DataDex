package main

import (
	"fmt"
	"net/http"
	"strconv"
	"smash-datadex/api"
	"html/template"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	// Test temporaire des 3 endpoints
	fighters, err := api.GetAllFighters()
	if err != nil {
		fmt.Fprintln(w, "Erreur fighters :", err)
		return
	}
	numPage, err := strconv.Atoi(r.URL.Query().Get("page"))
if err != nil || numPage < 1 {
    numPage = 1
}
parPage, err := strconv.Atoi(r.URL.Query().Get("par-page"))
if err != nil || (parPage != 9 && parPage != 18 && parPage != 27 && parPage != 86) {
    parPage = 9
}
	
data := make(map[string]any)

taillePage := parPage
total := len(fighters)

totalPages := total / taillePage
if total % taillePage != 0 {
    totalPages++
}

numPage = min(numPage, max(1, totalPages))

debut := (numPage - 1) * taillePage
fin := min(debut + taillePage, total)

data["Fighters"] = fighters[debut:fin]
data["current_page"]= numPage
data["par_page"] = parPage
data["past_page"]= numPage-1
data["next_page"]= numPage+1
data["has_previous"] = numPage > 1
data["has_next"] = numPage < totalPages
	page, err := template.ParseFiles("templates/home.html", "templates/layout.html")
	if err != nil {
    fmt.Println("Erreur de chargement des templates :", err)
    http.Error(w, "Impossible de charger la page", http.StatusInternalServerError)
    return
}

	page.ExecuteTemplate(w,"home.html",data)

	
}
func main() {
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	
	http.HandleFunc("/", homeHandler)
	
	fmt.Println("Serveur sur http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Erreur lors du démarrage du serveur :", err)
	}
}
