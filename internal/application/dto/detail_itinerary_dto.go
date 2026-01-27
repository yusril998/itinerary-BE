package dto

type DetailRequest struct {
	Name     string `json:"name"`
	Location string `json:"location"`
}

type NearbyAttractionResponse struct {
	Name                       string  `json:"name"`
	Category                   string  `json:"category"`
	DistanceKm                 float64 `json:"distance_km"`
	EstimatedTravelTimeMinutes int     `json:"estimated_travel_time_minutes"`
	Rating                     float64 `json:"rating"`
	ReviewCount                int     `json:"review_count"`
	Description                string  `json:"description"`
	PhotoURL                   string  `json:"photo_url"`
	Lat                        float64 `json:"lat"`
	Lon                        float64 `json:"lon"`
	GoogleMapsURL              string  `json:"google_maps_url"`
}

type DetailResponse struct {
	Name              string                     `json:"name"`
	Location          string                     `json:"location"`
	Description       string                     `json:"description"`
	Website           *string                    `json:"website"`
	Phone             *string                    `json:"phone"`
	Checkin           string                     `json:"checkin"`
	Checkout          string                     `json:"checkout"`
	Rating            float64                    `json:"rating"`
	ReviewSummary     string                     `json:"review_summary"`
	NearbyAttractions []NearbyAttractionResponse `json:"nearby_attractions"`
	PhotoURLs         []string                   `json:"photo_urls"`
	Lat               float64                    `json:"lat"`
	Lon               float64                    `json:"lon"`
	GoogleMapsURL     string                     `json:"google_maps_url"`
}
