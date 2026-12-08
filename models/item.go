package models


type Item struct {
	ID     int      `json:"id"`
	Name   string   `json:"name"`
	Series string   `json:"series"`
	Types  []string `json:"types"`
	Heavy  bool     `json:"heavy"`
	Image  string   `json:"image"`
}
