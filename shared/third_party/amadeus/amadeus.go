// amadeus_client.go
package amadeus

import (
	"fmt"
	"strconv"

	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/pkg/utils"
	sharedDTO "github.com/IT-RIN-AYOSATU/BE-ITINERARY-SHARED/shared/dto"
	"github.com/go-resty/resty/v2"
)

type Client struct {
	BaseURL string 
	Key     string // client_id
	Secret  string // client_secret
}

func (c *Client) getToken() (string, error) {
	var tok sharedDTO.TokenResp
	r := resty.New()
	resp, err := r.R().
		SetHeader("Content-Type", "application/x-www-form-urlencoded").
		SetBody(fmt.Sprintf("grant_type=client_credentials&client_id=%s&client_secret=%s", c.Key, c.Secret)).
		SetResult(&tok).
		Post(c.BaseURL + "/v1/security/oauth2/token")
	if err != nil {
		return "", err
	}
	if resp.IsError() || tok.AccessToken == "" {
		return "", fmt.Errorf("failed to get token: %s", resp.String())
	}
	return tok.AccessToken, nil
}

// origin="CGK", dest="SUB", date="2025-10-10", currency="IDR", max=5, maxPriceIDR=1500000
func (c *Client) SearchCheapest(origin, dest, date, currency string, max int, maxPrice string) (*sharedDTO.FlightPick, error) {
	token, err := c.getToken()
	if err != nil {
		return nil, err
	}
	endpoint := fmt.Sprintf("%s/v2/shopping/flight-offers?originLocationCode=%s&destinationLocationCode=%s&departureDate=%s&adults=1&currencyCode=%s",
		c.BaseURL, origin, dest, date, currency)

	if maxPrice != "" {
		endpoint += "&maxPrice=" + maxPrice
	}

	endpoint += fmt.Sprintf("&max=%d", max)

	var fo sharedDTO.FlightOffersResp
	resp, err := resty.New().R().
		SetHeader("Authorization", "Bearer "+token).
		SetResult(&fo).
		Get(endpoint)
	if err != nil {
		return nil, err
	}
	if resp.IsError() || len(fo.Data) == 0 {
		utils.Log.Info("no flight offers found for the query", "err", err)
	}

	best := -1.0
	var pick sharedDTO.FlightPick
	for _, d := range fo.Data {
		priceStr := d.Price.GrandTotal
		val, err := strconv.ParseFloat(priceStr, 64)
		if err != nil {
			continue
		}
		if best < 0 || val < best {
			best = val
			air := ""
			if len(d.Itineraries) > 0 && len(d.Itineraries[0].Segments) > 0 {
				air = d.Itineraries[0].Segments[0].CarrierCode
			}
			name := fo.Dictionaries.Carriers[air]
			pick = sharedDTO.FlightPick{
				AirlineCode: air,
				AirlineName: name,
				Total:       val,
				Currency:    d.Price.Currency,
			}
		}
	}
	if best < 0 {
		utils.Log.Info("failed to parse any price", "err", err)
	}
	return &pick, nil
}
