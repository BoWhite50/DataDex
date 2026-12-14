package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRoutes(t *testing.T) {
	server := routes()
	for _, tc := range []struct {
		path   string
		status int
		text   string
	}{
		{"/about", http.StatusOK, "À propos de DataDex"},
		{"/adresse-inconnue", http.StatusNotFound, "Erreur 404"},
		{"/item", http.StatusNotFound, "introuvable"},
		{"/favorites/toggle", http.StatusMethodNotAllowed, "Erreur 405"},
		{"/static/css/style.css", http.StatusOK, "#menu"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			server.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.text) {
				t.Fatalf("GET %s : HTTP %d, attendu %d avec %q", tc.path, w.Code, tc.status, tc.text)
			}
		})
	}
}
