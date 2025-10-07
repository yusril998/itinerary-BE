package utils

import "github.com/IT-RIN-AYOSATU/BE-ITINERARY-SHARED/shared/dto"

func RecalculateTotal(resp dto.ItineraryResponse) int {
	total := 0

	for _, d := range resp.Days {
		for _, a := range d.Activities {
			if a.Price > 0 {
				total += a.Price
			}
		}
	}

	return total
}
