package utils

import "github.com/IT-RIN-AYOSATU/BE-ITINERARY-SHARED/shared/dto"

func RecalculateTotal(resp dto.ItineraryResponse) int {
	total := 0

	total += resp.Journey.Departure.Price
	total += resp.Journey.Return.Price

	total += resp.Accommodation.Price

	for _, d := range resp.Days {
		for _, a := range d.Activities {
			total += a.Price
		}
		for _, m := range d.Meals {
			total += m.Price
		}
	}

	return total
}
