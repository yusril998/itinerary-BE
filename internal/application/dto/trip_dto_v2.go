package dto

type ItineraryV2 struct {
	Itinerary ItineraryDetailV2 `json:"itinerary"`
}

type ItineraryDetailV2 struct {
	TripName    string           `json:"trip_name"`
	Who         int              `json:"who"`
	Budget      string           `json:"budget"`
	Departure   string           `json:"departure"`
	Destination string           `json:"destination"`
	StartDate   string           `json:"start_date"`
	EndDate     string           `json:"end_date"`
	Days        []ItineraryDayV2 `json:"days"`
}

type ItineraryDayV2 struct {
	UUID    string            `json:"uuid"`
	Day     string            `json:"day"`
	Date    string            `json:"date"`
	Summary string            `json:"summary"`
	Items   []ItineraryItemV2 `json:"items"`
}

type ItineraryItemV2 struct {
	UUID          string  `json:"uuid"`
	Name          string  `json:"name"`
	Time          string  `json:"time"`
	Title         string  `json:"title"`
	Category      string  `json:"category"`
	Address       string  `json:"address"`
	AddressDetail string  `json:"address_detail"`
	CostEstimate  float64 `json:"cost_estimate"`
	DistanceKM    float64 `json:"distance_km"`
	Notes         string  `json:"notes"`
	GoogleMapsURL string  `json:"google_maps_url"`
	Lat           float64 `json:"lat"`
	Lon           float64 `json:"lon"`
}
