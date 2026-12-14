package api

import (
	"sync"

	"smash-datadex/models"
)

var (
	mu     sync.Mutex
	loaded bool

	cachedFighters []models.Fighter
	cachedStages   []models.Stage
	cachedItems    []models.Item
)

func LoadAll() error {
	mu.Lock()
	defer mu.Unlock()

	if loaded {
		return nil
	}

	fighters, err := GetAllFighters()
	if err != nil {
		return err
	}
	stages, err := GetAllStages()
	if err != nil {
		return err
	}
	items, err := GetAllItems()
	if err != nil {
		return err
	}

	cachedFighters, cachedStages, cachedItems = fighters, stages, items
	loaded = true
	return nil
}

func Fighters() ([]models.Fighter, error) {
	if err := LoadAll(); err != nil {
		return nil, err
	}
	return cachedFighters, nil
}

func Stages() ([]models.Stage, error) {
	if err := LoadAll(); err != nil {
		return nil, err
	}
	return cachedStages, nil
}

func Items() ([]models.Item, error) {
	if err := LoadAll(); err != nil {
		return nil, err
	}
	return cachedItems, nil
}
