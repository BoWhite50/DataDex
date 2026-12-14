package main

import (
	"net/url"
	"testing"
)

func TestPaginate(t *testing.T) {
	results := make([]int, 61)
	for i := range results {
		results[i] = i
	}

	for _, tc := range []struct {
		query                      string
		total, first, count, pages int
	}{
		{"", 61, 0, 10, 7},
		{"par-page=10&page=2", 61, 10, 10, 7},
		{"par-page=20&page=2", 61, 20, 20, 4},
		{"par-page=30&page=2", 60, 30, 30, 2},
		{"par-page=30&page=99", 61, 60, 1, 3},
		{"par-page=86&page=-1", 61, 0, 10, 7},
		{"par-page=20&page=4", 0, 0, 0, 0},
	} {
		t.Run(tc.query, func(t *testing.T) {
			u := &url.URL{Path: "/items", RawQuery: tc.query}
			page, nav := paginate(results[:tc.total], u)
			if len(page) != tc.count || (len(page) > 0 && page[0] != tc.first) || nav.TotalPages != tc.pages {
				t.Fatalf("page = %v, pagination = %+v", page, nav)
			}
			if (nav.PreviousURL != "") != (tc.first > 0) || (nav.NextURL != "") != (tc.first+tc.count < tc.total) {
				t.Fatalf("liens de pagination incorrects : %+v", nav)
			}
		})
	}
}

func TestPaginationKeepsFilters(t *testing.T) {
	u, err := url.Parse("/stages?serie=A%26B&jeu=Wii+U&par-page=20&page=2")
	if err != nil {
		t.Fatal(err)
	}
	original := u.String()
	_, nav := paginate(make([]int, 45), u)
	for want, link := range map[string]string{"1": nav.PreviousURL, "3": nav.NextURL} {
		target, err := url.Parse(link)
		if err != nil {
			t.Fatal(err)
		}
		query := target.Query()
		if target.Path != u.Path || query.Get("page") != want || query.Get("par-page") != "20" ||
			query.Get("serie") != "A&B" || query.Get("jeu") != "Wii U" {
			t.Errorf("lien incorrect vers la page %s : %s", want, link)
		}
	}
	if u.String() != original {
		t.Error("la pagination a modifié l’URL de retour des favoris")
	}
}
