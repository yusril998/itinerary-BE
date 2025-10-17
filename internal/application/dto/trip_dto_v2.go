package dto

// ✅ Request baru
type TripRequestV2 struct {
	TripName    string `json:"trip_name" validate:"required"`
	Who         int    `json:"who" validate:"required,min=1"`
	Budget      string `json:"budget" validate:"required"` // total budget dalam IDR
	Departure   string `json:"departure" validate:"required"`
	Destination string `json:"destination" validate:"required"`
	StartDate   string `json:"start_date" validate:"required"`
	EndDate     string `json:"end_date" validate:"required"`
}

// ✅ Response baru
type TripPlanV2 struct {
	TripName    string      `json:"trip_name"`
	Who         int         `json:"who"`
	Budget      string      `json:"budget"`
	Departure   string      `json:"departure"`
	Destination string      `json:"destination"`
	StartDate   string      `json:"start_date"`
	EndDate     string      `json:"end_date"`
	Meta        MetaV2      `json:"meta"`
	Flights     []FlightV2  `json:"flight_options"`
	Itinerary   ItineraryV2 `json:"itinerary"`
}

type MetaV2 struct {
	Disclaimer string `json:"disclaimer"`
	Generated  string `json:"generated_at"`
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
	FareEstimate    float64 `json:"fare_estimate"`
	Notes           string  `json:"notes"`
}

type ItineraryV2 struct {
	TripName    string      `json:"trip_name"`
	Who         int         `json:"who"`
	Budget      string      `json:"budget"`
	Departure   string      `json:"departure"`
	Destination string      `json:"destination"`
	StartDate   string      `json:"start_date"`
	EndDate     string      `json:"end_date"`
	Days        []ItinDayV2 `json:"days"`
}

type ItinDayV2 struct {
	UUID    string       `json:"uuid"`
	Day     string       `json:"day"`
	Date    string       `json:"date"`
	Summary string       `json:"summary"`
	Items   []ItinItemV2 `json:"items"`
}

type ItinItemV2 struct {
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
