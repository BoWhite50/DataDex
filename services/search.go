package services

import (
	"strings"

	"smash-datadex/models"
)

func SearchFighters(fighters []models.Fighter, query string) []models.Fighter {

	query = strings.ToLower(strings.TrimSpace(query))

	if query == "" {
		return fighters
	}

	var results []models.Fighter

	for _, f := range fighters {
		name := strings.ToLower(f.Name)
		series := strings.ToLower(f.Series)

		if strings.Contains(name, query) || strings.Contains(series, query) {
			results = append(results, f)
		}
	}

	return results
}
