package services

import (
	"encoding/json"
	"errors"
	"os"

	"smash-datadex/models"
)

const favoritesFile = "data/favorites.json"

// LoadFavorites lit le fichier et renvoie la liste des slugs favoris.
func LoadFavorites() ([]string, error) {
	data, err := os.ReadFile(favoritesFile)

	if errors.Is(err, os.ErrNotExist) {
		return []string{}, nil
	}
	if err != nil {
		return nil, err
	}

	var slugs []string
	if err := json.Unmarshal(data, slugs); err != nil {
		return nil, err
	}
	return slugs, nil
}

func SaveFavorites(slugs []string) error {
	data, err := json.MarshalIndent(slugs, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(favoritesFile, data, 0644)
}

// AddFavorite ajoute un slug, sans créer de doublon.
func AddFavorite(slug string) error {
	slugs, err := LoadFavorites()
	if err != nil {
		return err
	}

	for _, s := range slugs {
		if s == slug {
			return nil
		}
	}

	slugs = append(slugs, slug)
	return SaveFavorites(slugs)
}

// RemoveFavorite enlève un slug. Si le slug n'est pas dans la liste,
// on renvoie une erreur (cas "favori inexistant" de la grille C10).
func RemoveFavorite(slug string) error {
	slugs, err := LoadFavorites()
	if err != nil {
		return err
	}

	kept := []string{}
	found := false

	for _, s := range slugs {
		if s == slug {
			found = true
			continue
		}
		kept = append(kept, s)
	}

	if !found {
		return errors.New("favori introuvable")
	}
	return SaveFavorites(kept)
}

func FavoriteFighters(fighters []models.Fighter, slugs []string) []models.Fighter {
	var results []models.Fighter
	for _, f := range fighters {
		for _, s := range slugs {
			if f.Slug == s {
				results = append(results, f)
				break
			}
		}
	}
	return results
}
