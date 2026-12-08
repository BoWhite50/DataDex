package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const BaseURL = "https://smash-ultimate-api.vercel.app/beta"

var client = http.Client{Timeout: 15 * time.Second}

func FetchJSON(url string, target any) error {
	resp, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("erreur lors de l'appel à l'API : %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("l'API a répondu %d", resp.StatusCode)
	}

	return json.NewDecoder(resp.Body).Decode(target)
}
