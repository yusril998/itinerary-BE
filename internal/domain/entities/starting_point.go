package entities

type FoursquarePlace struct {
	Name        string   `json:"name"`
	Address     []string `json:"address"`
	Category    string   `json:"category"`
	Coordinates string   `json:"coordinates"`
	Link        string   `json:"link"`
}
