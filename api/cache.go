package api

import (
	"sync"

	"smash-datadex/models"
)

// Chaque collection est chargée à la première demande. Une panne sur un
// endpoint ne bloque pas les autres et le prochain appel peut réessayer.
type collection[T any] struct {
	mu      sync.Mutex
	loaded  bool
	entries []T
}

func (c *collection[T]) get(fetch func() ([]T, error)) ([]T, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.loaded {
		entries, err := fetch()
		if err != nil {
			return nil, err
		}
		c.entries = entries
		c.loaded = true
	}
	return c.entries, nil
}

var (
	fighters collection[models.Fighter]
	stages   collection[models.Stage]
	items    collection[models.Item]
)

func Fighters() ([]models.Fighter, error) { return fighters.get(GetAllFighters) }
func Stages() ([]models.Stage, error)     { return stages.get(GetAllStages) }
func Items() ([]models.Item, error)       { return items.get(GetAllItems) }
