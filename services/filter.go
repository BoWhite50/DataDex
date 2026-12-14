package services

import (
	"strings"

	"smash-datadex/models"
)

func FilterBySeries(fighters []models.Fighter, series string) []models.Fighter {

	series = strings.ToLower(strings.TrimSpace(series))

	if series == "" {
		return fighters
	}

	var results []models.Fighter

	for _, f := range fighters {

		if strings.EqualFold(f.Series, series) {
			results = append(results, f)
		}
	}

	return results
}

func FilterByAvailability(fighters []models.Fighter, availability string) []models.Fighter {

	availability = strings.ToLower(strings.TrimSpace(availability))

	if availability == "" {
		return fighters
	}

	var results []models.Fighter

	for _, f := range fighters {

		if strings.EqualFold(f.Availability, availability) {
			results = append(results, f)
		}
	}

	return results
}

func FilterByGame(fighters []models.Fighter, game string) []models.Fighter {
	game = strings.TrimSpace(game)

	if game == "" {
		return fighters
	}

	var results []models.Fighter

	for _, f := range fighters {
		if game == "new" {
			if len(f.AlsoAppearsIn) == 0 {
				results = append(results, f)
			}
			continue
		}

		for _, g := range f.AlsoAppearsIn {
			if strings.EqualFold(g, game) {
				results = append(results, f)
				break
			}
		}
	}

	return results
}

func FilterFighters(fighters []models.Fighter, q, serie, dispo, jeu string) []models.Fighter {
	results := SearchFighters(fighters, q)
	results = FilterBySeries(results, serie)
	results = FilterByAvailability(results, dispo)
	results = FilterByGame(results, jeu)
	return results
}
