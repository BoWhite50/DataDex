package handlers

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
)

func RenderError(w http.ResponseWriter, status int, message string) {
	if err := render(w, status, "error.html", map[string]any{"Code": status, "Message": message}); err != nil {
		log.Println(err)
		http.Error(w, message, status)
	}
}

func RenderPage(w http.ResponseWriter, filename string, data map[string]any) {
	if err := render(w, http.StatusOK, filename, data); err != nil {
		log.Println(err)
		RenderError(w, http.StatusInternalServerError, "Impossible de charger la page.")
	}
}

func render(w http.ResponseWriter, status int, filename string, data map[string]any) error {
	page, err := template.ParseFiles("templates/"+filename, "templates/layout.html")
	if err != nil {
		return err
	}
	var html bytes.Buffer
	if err := page.ExecuteTemplate(&html, filename, data); err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if _, err := html.WriteTo(w); err != nil {
		log.Println("Envoi de la page :", err)
	}
	return nil
}
