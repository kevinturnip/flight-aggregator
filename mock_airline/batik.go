package mockairline

import (
	"bookcabin/model"
	"bookcabin/redis"
	"bookcabin/utils"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"
)

type BatikAdapter struct {
	Flights []BatikFlight
}

type BatikResponse struct {
	Code    int           `json:"code"`
	Message string        `json:"message"`
	Results []BatikFlight `json:"results"`
}
type BatikFlight struct {
	FlightNumber      string `json:"flightNumber"`
	AirlineName       string `json:"airlineName"`
	AirlineIATA       string `json:"airlineIATA"`
	Origin            string `json:"origin"`
	Destination       string `json:"destination"`
	DepartureDateTime string `json:"departureDateTime"`
	ArrivalDateTime   string `json:"arrivalDateTime"`
	TravelTime        string `json:"travelTime"`
	NumberOfStops     int    `json:"numberOfStops"`
	Fare              struct {
		BasePrice    int    `json:"basePrice"`
		Taxes        int    `json:"taxes"`
		TotalPrice   int    `json:"totalPrice"`
		CurrencyCode string `json:"currencyCode"`
		Class        string `json:"class"`
	} `json:"fare"`
	SeatsAvailable  int      `json:"seatsAvailable"`
	AircraftModel   string   `json:"aircraftModel"`
	BaggageInfo     string   `json:"baggageInfo"`
	OnboardServices []string `json:"onboardServices"`
	Connections     []struct {
		StopAirport  string `json:"stopAirport"`
		StopDuration string `json:"stopDuration"`
	} `json:"connections,omitempty"`
}

func GetBatikFlights() (response BatikResponse) {
	ctx := context.Background()
	rdb := redis.NewRedisClient()
	val, err := rdb.Get(ctx, "batik").Result()
	if err != nil {
		fmt.Print(err)
	}
	json.Unmarshal([]byte(val), &response)
	return
}

func GetBatikFlightsByFilter(criteria model.SearchCriteria) (response []BatikFlight) {

	data := GetBatikFlights()
	depDate, err := time.Parse("2006-01-02", criteria.DepartureDate)
	if err != nil {
		panic(err)
	}

	// var result []BatikFlight
	fy, fm, fd := depDate.Date()

	for _, f := range data.Results {

		if f.Origin != criteria.Origin {
			continue
		}

		if f.Destination != criteria.Destination {
			continue
		}

		flightTime, err := time.Parse("2006-01-02T15:04:05-0700", f.DepartureDateTime)
		arrTime, err := time.Parse("2006-01-02T15:04:05-0700", f.ArrivalDateTime)
		if err != nil {
			continue
		}

		y, m, d := flightTime.Date()
		if y != fy || m != fm || d != fd {
			continue
		}

		if f.SeatsAvailable < criteria.Passengers {
			continue
		}

		if !matchCabinClass(criteria.CabinClass, f.Fare.Class) {
			continue
		}

		if criteria.MinPrice > 0 && f.Fare.TotalPrice < criteria.MinPrice {
			continue
		}
		if criteria.MaxPrice > 0 && f.Fare.TotalPrice > criteria.MaxPrice {
			continue
		}
		// Determine number of stops
		stops := f.NumberOfStops
		if stops == 0 && len(f.Connections) > 0 {
			stops = len(f.Connections)
		}
		log.Println("filter max stop:", criteria.MaxStops, "== stops: ", stops)

		if criteria.MaxStops != nil && stops > *criteria.MaxStops {
			continue
		}

		// Filter by max stops if provided
		if criteria.MaxStops != nil && stops > *criteria.MaxStops {
			continue
		}
		durationMin := utils.ParseTravelTime(f.TravelTime)
		if criteria.MinDuration > 0 && durationMin < criteria.MinDuration {
			continue
		}
		if criteria.MaxDuration > 0 && durationMin > criteria.MaxDuration {
			continue
		}

		// Departure/Arrival window
		if criteria.DepartureAfter != "" {
			t, _ := time.Parse("15:04", criteria.DepartureAfter)
			if flightTime.Hour() < t.Hour() || (flightTime.Hour() == t.Hour() && flightTime.Minute() < t.Minute()) {
				continue
			}
		}
		if criteria.DepartureBefore != "" {
			t, _ := time.Parse("15:04", criteria.DepartureBefore)
			if flightTime.Hour() > t.Hour() || (flightTime.Hour() == t.Hour() && flightTime.Minute() > t.Minute()) {
				continue
			}
		}
		if criteria.ArrivalAfter != "" {
			t, _ := time.Parse("15:04", criteria.ArrivalAfter)
			if arrTime.Hour() < t.Hour() || (arrTime.Hour() == t.Hour() && arrTime.Minute() < t.Minute()) {
				continue
			}
		}
		if criteria.ArrivalBefore != "" {
			t, _ := time.Parse("15:04", criteria.ArrivalBefore)
			if arrTime.Hour() > t.Hour() || (arrTime.Hour() == t.Hour() && arrTime.Minute() > t.Minute()) {
				continue
			}
		}

		// Airline filter
		if len(criteria.Airlines) > 0 {
			found := false
			for _, aName := range criteria.Airlines {
				if strings.EqualFold(aName, f.AirlineName) {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}

		response = append(response, f)
	}
	return
}
func matchCabinClass(filterClass, airlineClass string) bool {
	if filterClass == "economy" && airlineClass == "Y" {
		return true
	}
	return false
}

func Batikparser(data []BatikFlight) []model.UnifiedFlight {
	var result []model.UnifiedFlight

	for _, f := range data {
		flightTime, err := time.Parse("2006-01-02T15:04:05-0700", f.DepartureDateTime)
		if err != nil {
			fmt.Println(err)
		}
		depTime := utils.ParseTimeOrZero(f.DepartureDateTime)
		arrTime := utils.ParseTimeOrZero(f.ArrivalDateTime)
		durationMinutes := int(arrTime.Sub(depTime).Minutes())

		result = append(result, model.UnifiedFlight{
			ID:           f.FlightNumber + "_Batik",
			Provider:     "Batik",
			FlightNumber: f.FlightNumber,
			Departure: model.FlightPoint{
				Airport:   f.Origin,
				City:      utils.Citycode(f.Origin),
				DateTime:  f.DepartureDateTime,
				Timestamp: flightTime.Unix(),
			},
			Arrival: model.FlightPoint{
				Airport:   f.Destination,
				City:      utils.Citycode(f.Destination),
				DateTime:  f.ArrivalDateTime,
				Timestamp: arrTime.Unix(),
			},
			Duration: model.FlightDuration{
				TotalMinutes: durationMinutes,
				Formatted:    utils.FormatDuration(durationMinutes),
			}, Stops: f.NumberOfStops,
			Price:          model.PriceInfo{Amount: f.Fare.BasePrice, Currency: "IDR"},
			AvailableSeats: f.SeatsAvailable,
			CabinClass:     f.Fare.Class,
			Aircraft:       nil,        // Batik JSON has no aircraft info
			Amenities:      []string{}, // Batik JSON has no amenities info
			Baggage: model.BaggageInfo{ // Batik has "Cabin baggage only, checked bags additional fee" in baggage_note
				CarryOn: "Cabin baggage only",
				Checked: "Additional fee",
			},
		})
	}
	time.Sleep(400 * time.Millisecond)
	return result
}
