package main

import (
	"fmt"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"smash-datadex/api"
	"smash-datadex/handlers"
	"smash-datadex/models"
	"smash-datadex/services"
)

var favoriteStore = services.FavoritesStore{Path: "data/favorites.json"}

func renderCatalogPage(
	w http.ResponseWriter,
	r *http.Request,
	filename string,
	data map[string]any,
) {
	favorites, err := favoriteStore.Load()
	if err != nil {
		log.Println("Lecture des favoris :", err)
		handlers.RenderError(w, http.StatusInternalServerError, "Impossible de lire les favoris")
		return
	}

	favoriteKeys := make(map[string]bool)
	for _, favorite := range favorites {
		favoriteKeys[favorite.Key] = true
	}

	data["Favorites"] = favorites
	data["FavoriteKeys"] = favoriteKeys
	data["ReturnTo"] = r.URL.RequestURI()

	handlers.RenderPage(w, filename, data)
}

func favoritesHandler(w http.ResponseWriter, r *http.Request) {
	renderCatalogPage(w, r, "favorites.html", map[string]any{})
}

func detailHandler(kind, parameter string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		entry, found, err := services.FindEntry(kind + ":" + r.URL.Query().Get(parameter))
		if err != nil {
			log.Println("Chargement de la fiche :", err)
			handlers.RenderError(w, http.StatusBadGateway, "Impossible de charger la fiche")
			return
		}
		if !found {
			handlers.RenderError(w, http.StatusNotFound, "Cette ressource est introuvable.")
			return
		}

		renderCatalogPage(w, r, "detail.html", map[string]any{"Entry": entry})
	}
}

func toggleFavoriteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		handlers.RenderError(w, http.StatusMethodNotAllowed, "Utilise une étoile pour modifier les favoris.")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	if err := r.ParseForm(); err != nil {
		handlers.RenderError(w, http.StatusBadRequest, "Formulaire invalide")
		return
	}

	key := r.PostForm.Get("key")
	entry, found, err := services.FindEntry(key)
	if err != nil {
		log.Println("Vérification du favori :", err)
		handlers.RenderError(w, http.StatusBadGateway, "Impossible de vérifier le favori")
		return
	}
	if !found {
		handlers.RenderError(w, http.StatusNotFound, "Cette ressource est introuvable.")
		return
	}

	if err := favoriteStore.Toggle(entry); err != nil {
		log.Println("Enregistrement des favoris :", err)
		handlers.RenderError(w, http.StatusInternalServerError, "Impossible de modifier les favoris")
		return
	}

	http.Redirect(w, r, favoriteReturnURL(r.PostForm.Get("return")), http.StatusSeeOther)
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
	fighters, err := api.Fighters()
	if err != nil {
		fmt.Println("Erreur de récupération des combattants :", err)
		handlers.RenderError(w, http.StatusBadGateway, "Impossible de récupérer les combattants")
		return
	}

	query := r.URL.Query()
	search := strings.TrimSpace(query.Get("q"))
	serie := query.Get("serie")
	disponibilite := query.Get("disponibilite")
	jeu := query.Get("jeu")

	var series []string
	for _, fighter := range fighters {
		if fighter.Series != "" && !slices.Contains(series, fighter.Series) {
			series = append(series, fighter.Series)
		}
	}
	slices.Sort(series)

	resultats := services.FilterFighters(fighters, search, serie, disponibilite, jeu)

	page, nav := paginate(resultats, r.URL)
	data := map[string]any{
		"Fighters":      page,
		"Pagination":    nav,
		"q":             search,
		"serie":         serie,
		"disponibilite": disponibilite,
		"jeu":           jeu,
		"Series":        series,
	}

	renderCatalogPage(w, r, "home.html", data)
}

func itemsHandler(w http.ResponseWriter, r *http.Request) {
	items, err := api.Items()
	if err != nil {
		fmt.Println("Erreur de récupération des objets :", err)
		handlers.RenderError(w, http.StatusBadGateway, "Impossible de récupérer les objets")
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

		rechercheOK := strings.Contains(strings.ToLower(item.Name), recherche) || strings.Contains(strings.ToLower(item.Series), recherche)
		serieCorrespond := serie == "" || item.Series == serie
		typeCorrespond := typeObjet == "" || slices.Contains(item.Types, typeObjet)
		poidsCorrespond := poids == "" || item.Heavy == (poids == "lourd")

		if rechercheOK && serieCorrespond && typeCorrespond && poidsCorrespond {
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
	stages, err := api.Stages()
	if err != nil {
		fmt.Println("Erreur de récupération des arènes :", err)
		handlers.RenderError(w, http.StatusBadGateway, "Impossible de récupérer les arènes")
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

		rechercheOK := strings.Contains(strings.ToLower(stage.Name), recherche) || strings.Contains(strings.ToLower(stage.Series), recherche)
		serieCorrespond := serie == "" || stage.Series == serie
		disponibiliteCorrespond := disponibilite == "" || stage.Availability == disponibilite
		jeuCorrespond := jeu == "" || slices.Contains(stage.AlsoAppearsIn, jeu)

		if rechercheOK && serieCorrespond && disponibiliteCorrespond && jeuCorrespond {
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

func routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	mux.HandleFunc("GET /{$}", homeHandler)
	mux.HandleFunc("GET /stages", stagesHandler)
	mux.HandleFunc("GET /items", itemsHandler)
	mux.HandleFunc("GET /fighter", detailHandler("fighter", "slug"))
	mux.HandleFunc("GET /stage", detailHandler("stage", "id"))
	mux.HandleFunc("GET /item", detailHandler("item", "id"))
	mux.HandleFunc("GET /favorites", favoritesHandler)
	mux.HandleFunc("/favorites/toggle", toggleFavoriteHandler)
	mux.HandleFunc("GET /about", func(w http.ResponseWriter, r *http.Request) {
		handlers.RenderPage(w, "about.html", nil)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		handlers.RenderError(w, http.StatusNotFound, "Cette adresse ne correspond à aucune page de DataDex.")
	})
	return mux
}

func main() {
	fmt.Println("Serveur sur http://localhost:8080")
	if err := http.ListenAndServe(":8080", routes()); err != nil {
		log.Fatal(err)
	}
}
