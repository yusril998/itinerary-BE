package dto

type ItineraryV2 struct {
	Itinerary ItineraryDetailV2 `json:"itinerary"`
}

type ItineraryDetailV2 struct {
	TripName          string           `json:"trip_name"`
	Who               string           `json:"who"`
	Budget            string           `json:"budget"`
	SuggestBudget     string           `json:"suggest_budget"`
	Departure         string           `json:"departure"`
	Destination       string           `json:"destination"`
	StartDate         string           `json:"start_date"`
	EndDate           string           `json:"end_date"`
	StartingPoint     string           `json:"starting_point"`
	EatInADay         string           `json:"eat_in_a_day"`
	DestinationInADay string           `json:"destination_in_a_day"`
	TravelVibe        string           `json:"travel_vibe"`
	Days              []ItineraryDayV2 `json:"days"`
}

type ItineraryDayV2 struct {
	UUID    string            `json:"uuid"`
	Day     string            `json:"day"`
	Date    string            `json:"date"`
	Summary string            `json:"summary"`
	Items   []ItineraryItemV2 `json:"items"`
}

type ItineraryItemV2 struct {
	UUID                       string `json:"uuid"`
	Name                       string `json:"name"`
	Time                       string `json:"time"`
	Title                      string `json:"title"`
	Category                   string `json:"category"`
	Address                    string `json:"address"`
	AddressDetail              string `json:"address_detail"`
	CostEstimate               string `json:"cost_estimate"`
	DistanceKM                 string `json:"distance_km"`
	TransportationCostEstimate string `json:"transportation_cost_estimate"`
	Vehicle                    string `json:"vehicle"`
	Notes                      string `json:"notes"`
	GoogleMapsURL              string `json:"google_maps_url"`
	PhotoURL                   string `json:"photo_url"`
	Rating                     string `json:"rating"`
	UserRatingsTotal           string `json:"user_ratings_total"`
	Lat                        string `json:"lat"`
	Lon                        string `json:"lon"`
	Review                     string `json:"review"`
}

type FoursquarePlaceRequest struct {
	Departure string `json:"departure"`
	Lat       string `json:"lat"`
	Lon       string `json:"lon"`
}

type BudgetCheckResponse struct {
	Code     string                  `json:"code"`
	Messages string                  `json:"messages"`
	Data     BudgetCheckDataResponse `json:"data"`
}

type BudgetCheckDataResponse struct {
	Reason     string `json:"reason"`
	Suggestion string `json:"suggestion"`
}
