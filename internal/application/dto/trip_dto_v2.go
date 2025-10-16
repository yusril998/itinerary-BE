package dto

// TripRequestV2 merepresentasikan payload request dari client.
type TripRequestV2 struct {
	Origin          string `json:"origin" validate:"required"`
	DestinationCity string `json:"destination_city" validate:"required"`
	StartDate       string `json:"start_date" validate:"required"`
	EndDate         string `json:"end_date" validate:"required"`
	Adults          int    `json:"adults" validate:"required,min=1"`
	// Style           string `json:"style"`
	Budget int `json:"budget"`
}

// TripPlanV2 adalah bentuk response akhir ke client (disusun dari domain entity).
type TripPlanV2 struct {
	Meta struct {
		Disclaimer string `json:"disclaimer"`
		Generated  string `json:"generated_at"`
	} `json:"meta"`
	Flights   []FlightV2  `json:"flight_options"`
	Itinerary ItineraryV2 `json:"itinerary"`
}

type FlightV2 struct {
	RouteType       string  `json:"route_type"` // OUTBOUND|RETURN
	Carrier         string  `json:"carrier"`
	FlightNo        string  `json:"flight_no"`
	Origin          string  `json:"origin"`
	Destination     string  `json:"destination"`
	DepartTimeLocal string  `json:"depart_time_local"`
	ArriveTimeLocal string  `json:"arrive_time_local"`
	DurationMinutes int     `json:"duration_minutes"`
	FareUSD         float64 `json:"fare_estimate"`
	Notes           string  `json:"notes"`
}

type ItineraryV2 struct {
	Destination         string      `json:"destination"`
	StartDate           string      `json:"start_date"`
	EndDate             string      `json:"end_date"`
	DailyBudgetEstimate float64     `json:"daily_budget_estimate"`
	TotalBudgetEstimate float64     `json:"total_budget_estimate"`
	Days                []ItinDayV2 `json:"days"`
	Tips                []string    `json:"tips"`
}

type ItinDayV2 struct {
	Date    string       `json:"date"`
	Summary string       `json:"summary"`
	Items   []ItinItemV2 `json:"items"`
}

type ItinItemV2 struct {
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
	Lat           float64 `json:"lat,omitempty"`
	Lon           float64 `json:"lon,omitempty"`
}
