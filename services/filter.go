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
