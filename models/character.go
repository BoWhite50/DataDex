package models

type Character struct {
	ID          int        `json:"ID"`
	DisplayName string     `json:"displayName"`
	Universe    string     `json:"universe"`
	Images      []string   `json:"Images"`
	Attributes  Attributes `json:"attributes"`
}

// "attributes" dans le JSON
type Attributes struct {
	Speed    Speed   `json:"speed"`
	Jump     Jump     `json:"jump"`
	Traction float64 `json:"traction"`
}

// "speed" dans le JSON (doc : Character Speed)
type Speed struct {
	WalkSpeed float64 `json:"walkSpeed"`
	AirSpeed  float64 `json:"AirSpeed"`
	FallSpeed float64 `json:"fallSpeed"`
}

type Jump struct {
	FullHop float64 `json:"fullHop"`
	ShortHop float64 `json:"shortHop"`
	AirJump float64 `json:"airJump"`
}