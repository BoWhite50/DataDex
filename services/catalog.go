package services

import (
	"fmt"
	"net/url"
	"strings"

	"smash-datadex/api"
)

type CatalogEntry struct {
	Key          string
	Name         string
	Series       string
	Collection   string
	URL          string
	Image        string
	Availability string
	OtherGames   string
	Types        string
	Weight       string
}

func FindEntry(key string) (CatalogEntry, bool, error) {
	kind, id, ok := strings.Cut(key, ":")
	if !ok || id == "" {
		return CatalogEntry{}, false, nil
	}

	switch kind {
	case "fighter":
		fighters, err := api.Fighters()
		if err != nil {
			return CatalogEntry{}, false, err
		}
		for _, fighter := range fighters {
			if fighter.Slug == id {
				entry := CatalogEntry{
					Key:          key,
					Name:         fighter.Name,
					Series:       fighter.Series,
					Collection:   "Personnage",
					URL:          "/fighter?slug=" + url.QueryEscape(id),
					Availability: fighter.Availability,
					OtherGames:   strings.Join(fighter.AlsoAppearsIn, ", "),
				}
				if len(fighter.Alts) > 0 {
					entry.Image = fighter.Alts[0].Image
				}
				return entry, true, nil
			}
		}

	case "stage":
		stages, err := api.Stages()
		if err != nil {
			return CatalogEntry{}, false, err
		}
		for _, stage := range stages {
			if fmt.Sprint(stage.ID) == id {
				return CatalogEntry{
					Key:          key,
					Name:         stage.Name,
					Series:       stage.Series,
					Collection:   "Arène",
					URL:          "/stage?id=" + id,
					Image:        stage.Image,
					Availability: stage.Availability,
					OtherGames:   strings.Join(stage.AlsoAppearsIn, ", "),
				}, true, nil
			}
		}

	case "item":
		items, err := api.Items()
		if err != nil {
			return CatalogEntry{}, false, err
		}
		for _, item := range items {
			if fmt.Sprint(item.ID) == id {
				weight := "Non lourd"
				if item.Heavy {
					weight = "Lourd"
				}

				return CatalogEntry{
					Key:        key,
					Name:       item.Name,
					Series:     item.Series,
					Collection: "Objet",
					URL:        "/item?id=" + id,
					Image:      item.Image,
					Types:      strings.Join(item.Types, ", "),
					Weight:     weight,
				}, true, nil
			}
		}
	}

	return CatalogEntry{}, false, nil
}
