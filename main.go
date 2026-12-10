package main

import (
	"fmt"
	"net/http"
	"strconv"
	"smash-datadex/api"
	"html/template"
	"strings"
	"smash-datadex/models"
	"slices"

)


func stagesHandler(w http.ResponseWriter, r *http.Request) {
    stages, err := api.GetAllStages()
    if err != nil {
        fmt.Println("Erreur de récupération des arènes :", err)
        http.Error(w, "Impossible de récupérer les arènes", http.StatusBadGateway)
        return
    }

    page, err := template.ParseFiles("templates/stages.html", "templates/layout.html")
    if err != nil {
        fmt.Println("Erreur de chargement des templates :", err)
        http.Error(w, "Impossible de charger la page", http.StatusInternalServerError)
        return
    }

    data := map[string]any{"Stages": stages}
    if err := page.ExecuteTemplate(w, "stages.html", data); err != nil {
        fmt.Println("Erreur d'affichage des arènes :", err)
    }

}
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
query := r.URL.Query()
serie := query.Get("serie")
disponibilite := query.Get("disponibilite")
jeu := query.Get("jeu")
search := strings.ToLower(strings.TrimSpace(query.Get("q")))

var resultats []models.Fighter

for _, fighter := range fighters {
    nomCorrespond := strings.Contains(strings.ToLower(fighter.Name), search)
    serieCorrespond := serie == "" || strings.EqualFold(fighter.Series, serie)
    disponibiliteCorrespond := disponibilite == "" || strings.EqualFold(fighter.Availability, disponibilite)
    jeuCorrespond := jeu == "" || slices.Contains(fighter.AlsoAppearsIn, jeu)

    if nomCorrespond && serieCorrespond && disponibiliteCorrespond && jeuCorrespond {
        resultats = append(resultats, fighter)
    }
}

fighters = resultats
	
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
data["q"] = strings.TrimSpace(query.Get("q"))
data["serie"] = serie
data["disponibilite"] = disponibilite
data["jeu"] = jeu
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
	http.HandleFunc("/stages", stagesHandler)
	fmt.Println("Serveur sur http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Erreur lors du démarrage du serveur :", err)
	}
}
