package mockairline

import (
	"bookcabin/model"
	"bookcabin/redis"
	"bookcabin/utils"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type GarudaAdapter struct {
	Flights []GarudaFlight
}
type GarudaResponse struct {
	Status  string         `json:"status"`
	Flights []GarudaFlight `json:"flights"`
}
type GarudaFlight struct {
	FlightID    string `json:"flight_id"`
	Airline     string `json:"airline"`
	AirlineCode string `json:"airline_code"`
	Departure   struct {
		Airport  string    `json:"airport"`
		City     string    `json:"city"`
		Time     time.Time `json:"time"`
		Terminal string    `json:"terminal"`
	} `json:"departure"`
	Arrival struct {
		Airport  string    `json:"airport"`
		City     string    `json:"city"`
		Time     time.Time `json:"time"`
		Terminal string    `json:"terminal"`
	} `json:"arrival"`
	DurationMinutes int    `json:"duration_minutes"`
	Stops           int    `json:"stops"`
	Aircraft        string `json:"aircraft"`
	Price           struct {
		Amount   int    `json:"amount"`
		Currency string `json:"currency"`
	} `json:"price"`
	AvailableSeats int    `json:"available_seats"`
	FareClass      string `json:"fare_class"`
	Baggage        struct {
		CarryOn int `json:"carry_on"`
		Checked int `json:"checked"`
	} `json:"baggage"`
	Amenities []string `json:"amenities,omitempty"`
	Segments  []struct {
		FlightNumber string `json:"flight_number"`
		Departure    struct {
			Airport string    `json:"airport"`
			Time    time.Time `json:"time"`
		} `json:"departure"`
		Arrival struct {
			Airport string    `json:"airport"`
			Time    time.Time `json:"time"`
		} `json:"arrival"`
		DurationMinutes int `json:"duration_minutes"`
		LayoverMinutes  int `json:"layover_minutes,omitempty"`
	} `json:"segments,omitempty"`
}

func GetGarudaFlights() (response GarudaResponse) {
	ctx := context.Background()
	rdb := redis.NewRedisClient()
	val, err := rdb.Get(ctx, "garuda").Result()
	if err != nil {
		fmt.Print(err)
	}
	json.Unmarshal([]byte(val), &response)
	return
}

func GetGarudaFlightsByFilter(criteria model.SearchCriteria) (response []GarudaFlight) {
	// var result []GarudaFlight
	data := GetGarudaFlights()
	depDate, err := time.Parse("2006-01-02", criteria.DepartureDate)
	if err != nil {
		panic(err)
	}
	fy, fm, fd := depDate.Date()

	for _, f := range data.Flights {

		if f.Departure.Airport != criteria.Origin {
			continue
		}
		// fmt.Println("===lewat1====")
		if f.Arrival.Airport != criteria.Destination {
			continue
		}
		// fmt.Println("===lewat2====")

		y, m, d := f.Departure.Time.Date()
		if y != fy || m != fm || d != fd {
			continue
		}
		// fmt.Println("===lewat3====")
		if f.FareClass != criteria.CabinClass {
			continue
		}

		// fmt.Println("===lewat4====")

		if f.AvailableSeats < criteria.Passengers {
			continue
		}

		// Optional filters

		// Price range
		if criteria.MinPrice > 0 && f.Price.Amount < criteria.MinPrice {
			continue
		}
		if criteria.MaxPrice > 0 && f.Price.Amount > criteria.MaxPrice {
			continue
		}

		// Stops
		if criteria.MaxStops != nil && f.Stops > *criteria.MaxStops {
			continue
		}

		// Duration criteria
		if criteria.MinDuration > 0 && f.DurationMinutes < criteria.MinDuration {
			continue
		}
		if criteria.MaxDuration > 0 && f.DurationMinutes > criteria.MaxDuration {
			continue
		}

		// Departure time window (HH:MM)
		if criteria.DepartureAfter != "" {
			t, _ := time.Parse("15:04", criteria.DepartureAfter)
			if f.Departure.Time.Hour() < t.Hour() || (f.Departure.Time.Hour() == t.Hour() && f.Departure.Time.Minute() < t.Minute()) {
				continue
			}
		}
		if criteria.DepartureBefore != "" {
			t, _ := time.Parse("15:04", criteria.DepartureBefore)
			if f.Departure.Time.Hour() > t.Hour() || (f.Departure.Time.Hour() == t.Hour() && f.Departure.Time.Minute() > t.Minute()) {
				continue
			}
		}

		// Arrival time window
		if criteria.ArrivalAfter != "" {
			t, _ := time.Parse("15:04", criteria.ArrivalAfter)
			if f.Arrival.Time.Hour() < t.Hour() || (f.Arrival.Time.Hour() == t.Hour() && f.Arrival.Time.Minute() < t.Minute()) {
				continue
			}
		}
		if criteria.ArrivalBefore != "" {
			t, _ := time.Parse("15:04", criteria.ArrivalBefore)
			if f.Arrival.Time.Hour() > t.Hour() || (f.Arrival.Time.Hour() == t.Hour() && f.Arrival.Time.Minute() > t.Minute()) {
				continue
			}
		}
		// Airline filter
		if len(criteria.Airlines) > 0 {
			found := false
			for _, aName := range criteria.Airlines {
				if strings.EqualFold(aName, f.Airline) {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}
		// fmt.Println("===lewat5====")
		response = append(response, f)
	}
	time.Sleep(100 * time.Millisecond)

	return
}

func GarudaParser(data []GarudaFlight) []model.UnifiedFlight {
	var result []model.UnifiedFlight

	for _, f := range data {

		// Append to unified format
		result = append(result, model.UnifiedFlight{
			ID:           f.FlightID + "_Garuda",
			Provider:     "Garuda",
			FlightNumber: f.FlightID,
			Airline:      model.AirlineInfo{Name: f.Airline, Code: f.AirlineCode},
			Departure: model.FlightPoint{
				Airport:   f.Departure.Airport,
				City:      f.Departure.City,
				DateTime:  f.Departure.Time.Format(time.RFC3339),
				Timestamp: f.Departure.Time.Unix(),
			},
			Arrival: model.FlightPoint{
				Airport:   f.Arrival.Airport,
				City:      f.Arrival.City,
				DateTime:  f.Arrival.Time.Format(time.RFC3339),
				Timestamp: f.Arrival.Time.Unix(),
			},
			Duration: model.FlightDuration{
				TotalMinutes: f.DurationMinutes,
				Formatted:    utils.FormatDuration(f.DurationMinutes),
			},
			Stops:          f.Stops,
			Price:          model.PriceInfo{Amount: f.Price.Amount, Currency: "IDR"},
			AvailableSeats: f.AvailableSeats,
			CabinClass:     f.FareClass,
			Aircraft:       &f.Aircraft,
			Amenities:      f.Amenities,
			Baggage: model.BaggageInfo{
				CarryOn: utils.IntToString(f.Baggage.CarryOn) + " pcs",
				Checked: utils.IntToString(f.Baggage.Checked) + " pcs",
			},
		})
	}

	return result
}
