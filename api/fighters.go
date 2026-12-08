package api

import "smash-datadex/models"


func GetAllFighters() ([]models.Fighter, error) {
	var response struct {
		Items []models.Fighter `json:"items"`
	}

	err := FetchJSON(BaseURL+"/roster-slots?size=100", &response)
	if err != nil {
		return nil, err
	}
	return response.Items, nil
}
