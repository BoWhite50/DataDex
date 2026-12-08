package api

import "smash-datadex/models"


func GetAllItems() ([]models.Item, error) {
	var response struct {
		Items []models.Item `json:"items"`
	}

	err := FetchJSON(BaseURL+"/items?size=100", &response)
	if err != nil {
		return nil, err
	}
	return response.Items, nil
}
