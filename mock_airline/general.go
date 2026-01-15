package mockairline

import (
	"bookcabin/model"
	"sort"
	"strings"
)

type AirlineAdapter interface {
	Apply(filter model.SearchCriteria) []model.UnifiedFlight
}

func SortFlights(flights []model.UnifiedFlight, sortBy, sortOrder string) {
	asc := strings.ToLower(sortOrder) != "desc" // default ascending

	switch strings.ToLower(sortBy) {
	case "price":
		sort.Slice(flights, func(i, j int) bool {
			if asc {
				return flights[i].Price.Amount < flights[j].Price.Amount
			}
			return flights[i].Price.Amount > flights[j].Price.Amount
		})
	case "duration":
		sort.Slice(flights, func(i, j int) bool {
			if asc {
				return flights[i].Duration.TotalMinutes < flights[j].Duration.TotalMinutes
			}
			return flights[i].Duration.TotalMinutes > flights[j].Duration.TotalMinutes
		})
	case "departure":
		sort.Slice(flights, func(i, j int) bool {
			if asc {
				return flights[i].Departure.Timestamp < flights[j].Departure.Timestamp
			}
			return flights[i].Departure.Timestamp > flights[j].Departure.Timestamp
		})
	case "arrival":
		sort.Slice(flights, func(i, j int) bool {
			if asc {
				return flights[i].Arrival.Timestamp < flights[j].Arrival.Timestamp
			}
			return flights[i].Arrival.Timestamp > flights[j].Arrival.Timestamp
		})
	default:
		// No sorting
	}
}
