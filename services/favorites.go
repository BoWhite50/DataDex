package services

import (
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type FavoritesStore struct {
	Path string
	mu   sync.Mutex
}

type Favorite struct {
	Key        string
	Name       string
	Series     string
	Collection string
	URL        string
}

func (s *FavoritesStore) Load() ([]Favorite, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.load()
}

func (s *FavoritesStore) load() ([]Favorite, error) {
	content, err := os.ReadFile(s.Path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var favorites []Favorite
	if err := json.Unmarshal(content, &favorites); err != nil {
		// Les anciennes versions stockaient uniquement les slugs des personnages.
		var slugs []string
		if json.Unmarshal(content, &slugs) != nil {
			return nil, err
		}
		favorites = nil
		for _, slug := range slugs {
			favorites = append(favorites, Favorite{Key: "fighter:" + slug, Name: strings.ReplaceAll(slug, "-", " "), Collection: "Personnage", URL: "/fighter?slug=" + url.QueryEscape(slug)})
		}
	}
	return favorites, nil
}

func (s *FavoritesStore) save(favorites []Favorite) error {
	file, err := os.CreateTemp(filepath.Dir(s.Path), "favorites-*.json")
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

	return os.Rename(file.Name(), s.Path)
}

func (s *FavoritesStore) Toggle(entry CatalogEntry) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	favorites, err := s.load()
	if err != nil {
		return err
	}

	for i, favorite := range favorites {
		if favorite.Key == entry.Key {
			return s.save(append(favorites[:i], favorites[i+1:]...))
		}
	}

	favorites = append(favorites, Favorite{
		Key:        entry.Key,
		Name:       entry.Name,
		Series:     entry.Series,
		Collection: entry.Collection,
		URL:        entry.URL,
	})
	return s.save(favorites)
}
