package main

import (
	"bytes"
	"fmt"
	"html/template"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"smash-datadex/api"
	"smash-datadex/models"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fighters, err := api.GetAllFighters()
	if err != nil {
		fmt.Println("Erreur de récupération des combattants :", err)
		http.Error(w, "Impossible de récupérer les combattants", http.StatusBadGateway)
		return
	}

	query := r.URL.Query()

	numPage, err := strconv.Atoi(query.Get("page"))
	if err != nil || numPage < 1 {
		numPage = 1
	}

	parPage, err := strconv.Atoi(query.Get("par-page"))
	if err != nil || (parPage != 9 && parPage != 18 && parPage != 27 && parPage != 86) {
		parPage = 9
	}

	search := strings.TrimSpace(query.Get("q"))
	recherche := strings.ToLower(search)
	serie := query.Get("serie")
	disponibilite := query.Get("disponibilite")
	jeu := query.Get("jeu")

	var resultats []models.Fighter
	for _, fighter := range fighters {
		nomCorrespond := strings.Contains(strings.ToLower(fighter.Name), recherche)
		serieCorrespond := serie == "" || strings.EqualFold(fighter.Series, serie)
		disponibiliteCorrespond := disponibilite == "" || strings.EqualFold(fighter.Availability, disponibilite)
		jeuCorrespond := jeu == "" || slices.Contains(fighter.AlsoAppearsIn, jeu)

		if nomCorrespond && serieCorrespond && disponibiliteCorrespond && jeuCorrespond {
			resultats = append(resultats, fighter)
		}
	}

	total := len(resultats)
	totalPages := total / parPage
	if total%parPage != 0 {
		totalPages++
	}

	numPage = min(numPage, max(1, totalPages))
	debut := (numPage - 1) * parPage
	fin := min(debut+parPage, total)

	data := map[string]any{
		"Fighters":      resultats[debut:fin],
		"current_page":  numPage,
		"par_page":      parPage,
		"past_page":     numPage - 1,
		"next_page":     numPage + 1,
		"has_previous":  numPage > 1,
		"has_next":      numPage < totalPages,
		"q":             search,
		"serie":         serie,
		"disponibilite": disponibilite,
		"jeu":           jeu,
	}

	renderPage(w, "home.html", data)
}
func itemsHandler(w http.ResponseWriter, r *http.Request) {
	items, err := api.GetAllItems()
	if err != nil {
		fmt.Println("Erreur de récupération des objets :", err)
		http.Error(w, "Impossible de récupérer les objets", http.StatusBadGateway)
		return
	}

	query := r.URL.Query()
	search := strings.TrimSpace(query.Get("q"))
	recherche := strings.ToLower(search)
	serie := query.Get("serie")
	typeObjet := query.Get("type")
	poids := query.Get("poids")
	if poids != "lourd" && poids != "non-lourd" {
		poids = ""
	}

	var series, types []string
	var resultats []models.Item

	for _, item := range items {
		if item.Series != "" && !slices.Contains(series, item.Series) {
			series = append(series, item.Series)
		}
		for _, typeDisponible := range item.Types {
			if typeDisponible != "" && !slices.Contains(types, typeDisponible) {
				types = append(types, typeDisponible)
			}
		}

		nomCorrespond := strings.Contains(strings.ToLower(item.Name), recherche)
		serieCorrespond := serie == "" || item.Series == serie
		typeCorrespond := typeObjet == "" || slices.Contains(item.Types, typeObjet)
		poidsCorrespond := poids == "" || item.Heavy == (poids == "lourd")

		if nomCorrespond && serieCorrespond && typeCorrespond && poidsCorrespond {
			resultats = append(resultats, item)
		}
	}

	slices.Sort(series)
	slices.Sort(types)

	data := map[string]any{
		"Items":  resultats,
		"Q":      search,
		"Serie":  serie,
		"Type":   typeObjet,
		"Poids":  poids,
		"Series": series,
		"Types":  types,
	}

	renderPage(w, "items.html", data)
}

func stagesHandler(w http.ResponseWriter, r *http.Request) {
	stages, err := api.GetAllStages()
	if err != nil {
		fmt.Println("Erreur de récupération des arènes :", err)
		http.Error(w, "Impossible de récupérer les arènes", http.StatusBadGateway)
		return
	}

	query := r.URL.Query()
	search := strings.TrimSpace(query.Get("q"))
	recherche := strings.ToLower(search)
	serie := query.Get("serie")
	disponibilite := query.Get("disponibilite")
	jeu := query.Get("jeu")

	var series, disponibilites, jeux []string
	var resultats []models.Stage

	for _, stage := range stages {
		if stage.Series != "" && !slices.Contains(series, stage.Series) {
			series = append(series, stage.Series)
		}
		if stage.Availability != "" && !slices.Contains(disponibilites, stage.Availability) {
			disponibilites = append(disponibilites, stage.Availability)
		}
		for _, autreJeu := range stage.AlsoAppearsIn {
			if autreJeu != "" && !slices.Contains(jeux, autreJeu) {
				jeux = append(jeux, autreJeu)
			}
		}

		nomCorrespond := strings.Contains(strings.ToLower(stage.Name), recherche)
		serieCorrespond := serie == "" || stage.Series == serie
		disponibiliteCorrespond := disponibilite == "" || stage.Availability == disponibilite
		jeuCorrespond := jeu == "" || slices.Contains(stage.AlsoAppearsIn, jeu)

		if nomCorrespond && serieCorrespond && disponibiliteCorrespond && jeuCorrespond {
			resultats = append(resultats, stage)
		}
	}

	slices.Sort(series)
	slices.Sort(disponibilites)
	slices.Sort(jeux)

	data := map[string]any{
		"Stages":         resultats,
		"Q":              search,
		"Serie":          serie,
		"Disponibilite":  disponibilite,
		"Jeu":            jeu,
		"Series":         series,
		"Disponibilites": disponibilites,
		"Jeux":           jeux,
	}

	renderPage(w, "stages.html", data)
}

func renderPage(w http.ResponseWriter, filename string, data map[string]any) {
	page, err := template.ParseFiles("templates/"+filename, "templates/layout.html")
	if err != nil {
		fmt.Println("Erreur de chargement des templates :", err)
		http.Error(w, "Impossible de charger la page", http.StatusInternalServerError)
		return
	}

	var html bytes.Buffer
	if err := page.ExecuteTemplate(&html, filename, data); err != nil {
		fmt.Println("Erreur d'affichage du template :", err)
		http.Error(w, "Impossible d'afficher la page", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if _, err := html.WriteTo(w); err != nil {
		fmt.Println("Erreur d'envoi de la page :", err)
	}
}

func main() {
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/stages", stagesHandler)
	http.HandleFunc("/items", itemsHandler)
	fmt.Println("Serveur sur http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Erreur lors du démarrage du serveur :", err)
	}
}