package models


type Stage struct {
	ID            int      `json:"id"`
	Name          string   `json:"name"`
	Series        string   `json:"series"`
	Availability  string   `json:"availability"`
	AlsoAppearsIn []string `json:"also_appears_in"`
	Image         string   `json:"image"`
}
