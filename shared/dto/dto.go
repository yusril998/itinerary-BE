package dto

import "strings"

type ItineraryPrompt struct {
	IATAFrom   string `json:"iata_from"`
	IATAReturn string `json:"iata_return"`
	StartDate  string `json:"start_date"`
	Currency   string `json:"currency"`
	Budget     int    `json:"budget"`
}

func (i *ItineraryPrompt) ToLower() {
	i.IATAFrom = strings.ToLower(i.IATAFrom)
	i.IATAReturn = strings.ToLower(i.IATAReturn)
	i.Currency = strings.ToLower(i.Currency)
}

type ItineraryFormattedResponse struct {
	Result ItineraryResponse `json:"result"`
	Usage  interface{}       `json:"usage"`
}

type OpenRouterError struct {
	Error struct {
		Message string `json:"message"`
	} `json:"error"`
}

type ItineraryResponse struct {
	Days  []Day `json:"days"`
	Total int   `json:"total"`
}

type Day struct {
	Activities []Activity `json:"activities"`
}

type Activity struct {
	Category    string `json:"category"`
	Label       string `json:"label"`
	Title       string `json:"title"`
	Time        string `json:"time"`
	Duration    string `json:"duration"`
	Price       int    `json:"price"`
	AirlineName string `json:"airline_name"`
	AirlineCode string `json:"airline_code"`
	Currency    string `json:"currency"`
	Description string `json:"description"`
}

type OpenRouterResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Usage interface{} `json:"usage"`
}

type OpenRouterPrompt struct {
	Model       string              `json:"model"`
	Messages    []OpenRouterMessage `json:"messages"`
	Temperature float64             `json:"temperature"`
}

type OpenRouterMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type TokenResp struct {
	AccessToken string `json:"access_token"`
}

type FlightOffersResp struct {
	Data []struct {
		Price struct {
			GrandTotal string `json:"grandTotal"`
			Currency   string `json:"currency"`
		} `json:"price"`
		Itineraries []struct {
			Segments []struct {
				CarrierCode string `json:"carrierCode"`
			} `json:"segments"`
		} `json:"itineraries"`
	} `json:"data"`
	Dictionaries struct {
		Carriers map[string]string `json:"carriers"`
	} `json:"dictionaries"`
}

type FlightPick struct {
	AirlineCode string
	AirlineName string
	Total       float64
	Currency    string
}
