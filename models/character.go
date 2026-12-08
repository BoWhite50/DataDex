package models

type Fighter struct {
	Slug          string   `json:"slug"` 
	Name          string   `json:"name"`
	Series        string   `json:"series"`          
	Availability  string   `json:"availability"`    
	AlsoAppearsIn []string `json:"also_appears_in"` 
	Alts          []Alt    `json:"alts"`            
}

type Alt struct {
	Image string `json:"image"`
}
