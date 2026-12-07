package models

type Stage struct {
	ID             int    `json:"id"`
	StageName      string `json:"stageName"`
	IntroducedIn   string `json:"introducedIn"`
	Universe       string `json:"universe"`
	IsStarterStage bool   `json:"isStarterStage"`
}
