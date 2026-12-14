package handlers

import (
	"html/template"
	"net/http"
)

func RenderError(w http.ResponseWriter, status int, message string) {
	tmpl, err := template.ParseFiles("templates/error.html", "templates/layout.html")
	if err != nil {
		http.Error(w, message, status)
		return
	}

	data := map[string]any{
		"Code":    status,
		"Message": message,
	}

	w.WriteHeader(status)

	tmpl.ExecuteTemplate(w, "error.html", data)
}
