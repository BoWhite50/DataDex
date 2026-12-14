package services

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFavoritesAcrossCollections(t *testing.T) {
	path := filepath.Join(t.TempDir(), "favorites.json")
	if err := os.WriteFile(path, []byte(`["link"]`), 0600); err != nil {
		t.Fatal(err)
	}
	store := FavoritesStore{Path: path}
	for _, key := range []string{"stage:1", "item:1", "stage:1"} {
		if err := store.Toggle(CatalogEntry{Key: key}); err != nil {
			t.Fatal(err)
		}
	}
	reopened := FavoritesStore{Path: path}
	favorites, err := reopened.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(favorites) != 2 || favorites[0].Key != "fighter:link" || favorites[1].Key != "item:1" {
		t.Fatalf("favoris après relecture : %+v", favorites)
	}
}
