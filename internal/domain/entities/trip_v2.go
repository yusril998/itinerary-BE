package entities

// Entity domain (mirip DTO tapi berada di layer domain untuk memisahkan boundary)
type TripPlan struct {
	Meta struct {
		Disclaimer string
		Generated  string
	}
	Flights   []Flight
	Itinerary Itinerary
}

type Flight struct {
	RouteType       string
	Carrier         string
	FlightNo        string
	Origin          string
	Destination     string
	DepartTimeLocal string
	ArriveTimeLocal string
	DurationMinutes int
	FareUSD         float64
	Notes           string
}

type Itinerary struct {
	Destination         string
	StartDate           string
	EndDate             string
	DailyBudgetEstimate float64
	TotalBudgetEstimate float64
	Days                []ItinDay
	Tips                []string
}

type ItinDay struct {
	Date    string
	Summary string
	Items   []ItinItem
}

type ItinItem struct {
	Name          string
	Time          string
	Title         string
	Category      string
	Address       string
	AddressDetail string
	CostEstimate  float64
	DistanceKM    float64
	Notes         string
	GoogleMapsURL string
	Lat           float64
	Lon           float64
}
