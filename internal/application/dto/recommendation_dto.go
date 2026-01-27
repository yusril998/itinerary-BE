package dto

type RecommendationRequestV2 struct {
	Title    string `json:"title" validate:"required"`
	Category string `json:"category" validate:"required"`
	Location string `json:"location" validate:"required"`
}

type RecommendationResponseV2 struct {
	UUID    string `json:"uuid"`
	Name    string `json:"name"`
	Address string `json:"address"`
	Cost    string `json:"cost"`
}

type RecommendationResponseV3 struct {
	UUID                       string `json:"uuid"`
	Name                       string `json:"name"`
	Time                       string `json:"time"`
	Title                      string `json:"title"`
	Category                   string `json:"category"`
	Address                    string `json:"address"`
	AddressDetail              string `json:"address_detail"`
	GoogleMapsUrl              string `json:"google_maps_url"`
	CostEstimate               string `json:"cost_estimate"`
	DistanceKM                 string `json:"distance_km"`
	TransportationCostEstimate string `json:"transportation_cost_estimate"`
	Vehicle                    string `json:"vehicle"`
	Notes                      string `json:"notes"`
	Lat                        string `json:"lat"`
	Lon                        string `json:"lon"`
	PhotoURL                   string `json:"photo_url"`
	Rating                     string `json:"rating"`
	UserRatingsTotal           string `json:"user_ratings_total"`
	Review                     string `json:"review"`
}
