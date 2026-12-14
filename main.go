package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"smash-datadex/api"
	"smash-datadex/models"
	"strconv"
	"strings"
	"sync"
)

const favoritesFile = "data/favorites.json"

var favoritesMu sync.Mutex

type catalogEntry struct {
	Key          string
	Name         string
	Series       string
	Collection   string
	URL          string
	Image        string
	Availability string
	OtherGames   string
	Types        string
	Weight       string
}

type favoriteEntry struct {
	Key        string
	Name       string
	Series     string
	Collection string
	URL        string
}

func findEntry(key string) (catalogEntry, bool, error) {
	kind, id, ok := strings.Cut(key, ":")
	if !ok || id == "" {
		return catalogEntry{}, false, nil
	}

	switch kind {
	case "fighter":
		fighters, err := api.GetAllFighters()
		if err != nil {
			return catalogEntry{}, false, err
		}
		for _, fighter := range fighters {
			if fighter.Slug == id {
				entry := catalogEntry{
					Key:          key,
					Name:         fighter.Name,
					Series:       fighter.Series,
					Collection:   "Personnage",
					URL:          "/fighter?slug=" + url.QueryEscape(id),
					Availability: fighter.Availability,
					OtherGames:   strings.Join(fighter.AlsoAppearsIn, ", "),
				}
				if len(fighter.Alts) > 0 {
					entry.Image = fighter.Alts[0].Image
				}
				return entry, true, nil
			}
		}

	case "stage":
		stages, err := api.GetAllStages()
		if err != nil {
			return catalogEntry{}, false, err
		}
		for _, stage := range stages {
			if fmt.Sprint(stage.ID) == id {
				return catalogEntry{
					Key:          key,
					Name:         stage.Name,
					Series:       stage.Series,
					Collection:   "Arène",
					URL:          "/stage?id=" + id,
					Image:        stage.Image,
					Availability: stage.Availability,
					OtherGames:   strings.Join(stage.AlsoAppearsIn, ", "),
				}, true, nil
			}
		}

	case "item":
		items, err := api.GetAllItems()
		if err != nil {
			return catalogEntry{}, false, err
		}
		for _, item := range items {
			if fmt.Sprint(item.ID) == id {
				weight := "Non lourd"
				if item.Heavy {
					weight = "Lourd"
				}

				return catalogEntry{
					Key:        key,
					Name:       item.Name,
					Series:     item.Series,
					Collection: "Objet",
					URL:        "/item?id=" + id,
					Image:      item.Image,
					Types:      strings.Join(item.Types, ", "),
					Weight:     weight,
				}, true, nil
			}
		}
	}

	return catalogEntry{}, false, nil
}

func loadFavorites() ([]favoriteEntry, error) {
	content, err := os.ReadFile(favoritesFile)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var favorites []favoriteEntry
	if err := json.Unmarshal(content, &favorites); err != nil {
		return nil, err
	}
	return favorites, nil
}

func saveFavorites(favorites []favoriteEntry) error {
	file, err := os.CreateTemp(filepath.Dir(favoritesFile), "favorites-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(favorites); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}

	return os.Rename(file.Name(), favoritesFile)
}

func renderCatalogPage(
	w http.ResponseWriter,
	r *http.Request,
	filename string,
	data map[string]any,
) {
	favoritesMu.Lock()
	favorites, err := loadFavorites()
	favoritesMu.Unlock()
	if err != nil {
		log.Println("Lecture des favoris :", err)
		http.Error(w, "Impossible de lire les favoris", http.StatusInternalServerError)
		return
	}

	favoriteKeys := make(map[string]bool)
	for _, favorite := range favorites {
		favoriteKeys[favorite.Key] = true
	}

	data["Favorites"] = favorites
	data["FavoriteKeys"] = favoriteKeys
	data["ReturnTo"] = r.URL.RequestURI()

	renderPage(w, filename, data)
}

func favoritesHandler(w http.ResponseWriter, r *http.Request) {
	renderCatalogPage(w, r, "favorites.html", map[string]any{})
}

func detailHandler(kind, parameter string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		entry, found, err := findEntry(kind + ":" + r.URL.Query().Get(parameter))
		if err != nil {
			log.Println("Chargement de la fiche :", err)
			http.Error(w, "Impossible de charger la fiche", http.StatusBadGateway)
			return
		}
		if !found {
			http.NotFound(w, r)
			return
		}

		renderCatalogPage(w, r, "detail.html", map[string]any{"Entry": entry})
	}
}

func toggleFavoriteHandler(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Formulaire invalide", http.StatusBadRequest)
		return
	}

	key := r.PostForm.Get("key")
	entry, found, err := findEntry(key)
	if err != nil {
		log.Println("Vérification du favori :", err)
		http.Error(w, "Impossible de vérifier le favori", http.StatusBadGateway)
		return
	}
	if !found {
		http.NotFound(w, r)
		return
	}

	if err := toggleFavorite(entry); err != nil {
		log.Println("Enregistrement des favoris :", err)
		http.Error(w, "Impossible de modifier les favoris", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, favoriteReturnURL(r.PostForm.Get("return")), http.StatusSeeOther)
}

func toggleFavorite(entry catalogEntry) error {
	favoritesMu.Lock()
	defer favoritesMu.Unlock()

	favorites, err := loadFavorites()
	if err != nil {
		return err
	}

	for i, favorite := range favorites {
		if favorite.Key == entry.Key {
			return saveFavorites(append(favorites[:i], favorites[i+1:]...))
		}
	}

	favorites = append(favorites, favoriteEntry{
		Key:        entry.Key,
		Name:       entry.Name,
		Series:     entry.Series,
		Collection: entry.Collection,
		URL:        entry.URL,
	})
	return saveFavorites(favorites)
}

func favoriteReturnURL(value string) string {
	target, err := url.ParseRequestURI(value)
	if err != nil {
		return "/favorites"
	}

	switch target.Path {
	case "/", "/stages", "/items", "/favorites", "/fighter", "/stage", "/item":
		return (&url.URL{Path: target.Path, RawQuery: target.RawQuery}).RequestURI()
	default:
		return "/favorites"
	}
}

type pagination struct {
	Sizes       []int
	PerPage     int
	Current     int
	TotalPages  int
	PreviousURL string
	NextURL     string
}

func paginate[T any](results []T, u *url.URL) ([]T, pagination) {
	query := u.Query()
	sizes := []int{10, 20, 30}
	perPage, err := strconv.Atoi(query.Get("par-page"))
	if err != nil || !slices.Contains(sizes, perPage) {
		perPage = sizes[0]
	}

	totalPages := (len(results) + perPage - 1) / perPage
	current, err := strconv.Atoi(query.Get("page"))
	if err != nil || current < 1 {
		current = 1
	}
	current = min(current, max(1, totalPages))
	p := pagination{Sizes: sizes, PerPage: perPage, Current: current, TotalPages: totalPages}

	query.Set("par-page", strconv.Itoa(perPage))
	pageURL := func(page int) string {
		query.Set("page", strconv.Itoa(page))
		return u.Path + "?" + query.Encode()
	}
	if current > 1 {
		p.PreviousURL = pageURL(current - 1)
	}
	if current < totalPages {
		p.NextURL = pageURL(current + 1)
	}

	start := (current - 1) * perPage
	return results[start:min(start+perPage, len(results))], p
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fighters, err := api.GetAllFighters()
	if err != nil {
		fmt.Println("Erreur de récupération des combattants :", err)
		http.Error(w, "Impossible de récupérer les combattants", http.StatusBadGateway)
		return
	}

	query := r.URL.Query()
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

	page, nav := paginate(resultats, r.URL)
	data := map[string]any{
		"Fighters":      page,
		"Pagination":    nav,
		"q":             search,
		"serie":         serie,
		"disponibilite": disponibilite,
		"jeu":           jeu,
	}

	renderCatalogPage(w, r, "home.html", data)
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

	page, nav := paginate(resultats, r.URL)
	data := map[string]any{
		"Items":      page,
		"Pagination": nav,
		"Q":          search,
		"Serie":      serie,
		"Type":       typeObjet,
		"Poids":      poids,
		"Series":     series,
		"Types":      types,
	}

	renderCatalogPage(w, r, "items.html", data)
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

	page, nav := paginate(resultats, r.URL)
	data := map[string]any{
		"Stages":         page,
		"Pagination":     nav,
		"Q":              search,
		"Serie":          serie,
		"Disponibilite":  disponibilite,
		"Jeu":            jeu,
		"Series":         series,
		"Disponibilites": disponibilites,
		"Jeux":           jeux,
	}

	renderCatalogPage(w, r, "stages.html", data)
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
	http.HandleFunc("GET /fighter", detailHandler("fighter", "slug"))
	http.HandleFunc("GET /stage", detailHandler("stage", "id"))
	http.HandleFunc("GET /item", detailHandler("item", "id"))
	http.HandleFunc("GET /favorites", favoritesHandler)
	http.HandleFunc("POST /favorites/toggle", toggleFavoriteHandler)
	fmt.Println("Serveur sur http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Erreur lors du démarrage du serveur :", err)
	}
}
