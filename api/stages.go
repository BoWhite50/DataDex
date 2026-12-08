package api

import (
	"fmt"

	"smash-datadex/models"
)


func GetAllStages() ([]models.Stage, error) {
	var allStages []models.Stage

	for page := 1; ; page++ {
		var response struct {
			Items []models.Stage `json:"items"`
		}

		url := fmt.Sprintf("%s/stages?size=100&page=%d", BaseURL, page)
		err := FetchJSON(url, &response)
		if err != nil {
			return nil, err
		}

		if len(response.Items) == 0 {
			break 
		}
		allStages = append(allStages, response.Items...) 
	}

	return allStages, nil
}
