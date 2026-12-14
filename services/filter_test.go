package services

import (
	"testing"

	"smash-datadex/models"
)

func TestFilterFighters(t *testing.T) {
	fighters := []models.Fighter{
		{Name: "Link", Series: "Zelda", Availability: "Starter", AlsoAppearsIn: []string{"64"}},
		{Name: "Zelda", Series: "Zelda", Availability: "Unlockable", AlsoAppearsIn: []string{"Melee"}},
	}
	got := FilterFighters(fighters, " zeLDA ", "Zelda", "Starter", "64")
	if len(got) != 1 || got[0].Name != "Link" {
		t.Fatalf("recherche par série et filtres cumulés : %+v", got)
	}
	if got := FilterFighters(fighters, "Link", "", "", "Melee"); len(got) != 0 {
		t.Fatalf("filtre de jeu ignoré : %+v", got)
	}
}
