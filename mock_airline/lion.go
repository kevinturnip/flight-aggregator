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

type LionAdapter struct {
	Flights []LionFlight
}

type LionResponse struct {
	Success bool `json:"success"`
	Data    struct {
		AvailableFlights []LionFlight `json:"available_flights"`
	} `json:"data"`
}

type LionFlight struct {
	ID      string `json:"id"`
	Carrier struct {
		Name string `json:"name"`
		Iata string `json:"iata"`
	} `json:"carrier"`
	Route struct {
		From struct {
			Code string `json:"code"`
			Name string `json:"name"`
			City string `json:"city"`
		} `json:"from"`
		To struct {
			Code string `json:"code"`
			Name string `json:"name"`
			City string `json:"city"`
		} `json:"to"`
	} `json:"route"`
	Schedule struct {
		Departure         string `json:"departure"`
		DepartureTimezone string `json:"departure_timezone"`
		Arrival           string `json:"arrival"`
		ArrivalTimezone   string `json:"arrival_timezone"`
	} `json:"schedule"`
	FlightTime int  `json:"flight_time"`
	IsDirect   bool `json:"is_direct"`
	Pricing    struct {
		Total    int    `json:"total"`
		Currency string `json:"currency"`
		FareType string `json:"fare_type"`
	} `json:"pricing"`
	SeatsLeft int    `json:"seats_left"`
	PlaneType string `json:"plane_type"`
	Services  struct {
		WifiAvailable    bool `json:"wifi_available"`
		MealsIncluded    bool `json:"meals_included"`
		BaggageAllowance struct {
			Cabin string `json:"cabin"`
			Hold  string `json:"hold"`
		} `json:"baggage_allowance"`
	} `json:"services"`
	StopCount int `json:"stop_count,omitempty"`
	Layovers  []struct {
		Airport         string `json:"airport"`
		DurationMinutes int    `json:"duration_minutes"`
	} `json:"layovers,omitempty"`
}

func GetLionFlights() (response LionResponse) {
	ctx := context.Background()
	rdb := redis.NewRedisClient()
	val, err := rdb.Get(ctx, "lion").Result()
	if err != nil {
		fmt.Print(err)
	}
	json.Unmarshal([]byte(val), &response)
	return
}

func GetLionFlightsByFilter(criteria model.SearchCriteria) (response []LionFlight) {
	data := GetLionFlights()
	layout := "2006-01-02T15:04:05"

	for _, f := range data.Data.AvailableFlights {

		// Departure After
		depTime, err := time.Parse(layout, f.Schedule.Departure)
		if err != nil {
			continue
		}
		arrTime, err := time.Parse(layout, f.Schedule.Arrival)
		if err != nil {
			continue
		}

		// Apply timezone
		locDep, _ := time.LoadLocation(f.Schedule.DepartureTimezone)
		locArr, _ := time.LoadLocation(f.Schedule.ArrivalTimezone)
		depTime = depTime.In(locDep)
		arrTime = arrTime.In(locArr)

		// Mandatory filters
		if f.Route.From.Code != criteria.Origin || f.Route.To.Code != criteria.Destination {
			continue
		}
		if depTime.Format("2006-01-02") != criteria.DepartureDate {
			continue
		}
		if strings.ToLower(f.Pricing.FareType) != strings.ToLower(criteria.CabinClass) {
			continue
		}
		// Optional criterias
		if criteria.MinPrice > 0 && f.Pricing.Total < criteria.MinPrice {
			continue
		}
		if criteria.MaxPrice > 0 && f.Pricing.Total > criteria.MaxPrice {
			continue
		}

		stops := 0
		if !f.IsDirect {
			stops = 1
		}
		if criteria.MaxStops != nil && stops > *criteria.MaxStops {
			continue
		}

		if criteria.MinDuration > 0 && f.FlightTime < criteria.MinDuration {
			continue
		}
		if criteria.MaxDuration > 0 && f.FlightTime > criteria.MaxDuration {
			continue
		}
		fmt.Println(depTime.String(), "=================", criteria.DepartureAfter)

		// Departure / Arrival window
		if criteria.DepartureAfter != "" {
			t, _ := time.Parse("15:04", criteria.DepartureAfter)
			if depTime.Hour() < t.Hour() || (depTime.Hour() == t.Hour()) {
				continue
			}
		}
		if criteria.DepartureBefore != "" {
			t, _ := time.Parse("15:04", criteria.DepartureBefore)
			if depTime.Hour() < t.Hour() || (depTime.Hour() == t.Hour()) {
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

		// Airlines criteria
		if len(criteria.Airlines) > 0 {
			found := false
			for _, a := range criteria.Airlines {
				if strings.EqualFold(a, f.Carrier.Name) {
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

func LionParser(data []LionFlight) []model.UnifiedFlight {
	var result []model.UnifiedFlight

	for _, f := range data {
		// Filter origin/destination
		depTime := utils.ParseTimeOrZero(f.Schedule.Departure)
		arrTime := utils.ParseTimeOrZero(f.Schedule.Arrival)
		// durationMinutes := int(arrTime.Sub(depTime).Minutes())
		stops := 0
		if !f.IsDirect {
			stops = len(f.Layovers)
		}

		result = append(result, model.UnifiedFlight{
			ID:           f.ID + "_Lion",
			Provider:     "Lion",
			FlightNumber: f.ID,
			Airline:      model.AirlineInfo{Name: f.Carrier.Name, Code: f.Carrier.Iata},
			Departure: model.FlightPoint{
				Airport:   f.Route.From.Code,
				City:      f.Route.From.City,
				DateTime:  f.Schedule.Departure,
				Timestamp: depTime.Unix(),
			},
			Arrival: model.FlightPoint{
				Airport:   f.Route.To.Code,
				City:      f.Route.To.City,
				DateTime:  f.Schedule.Arrival,
				Timestamp: arrTime.Unix(),
			},
			Duration: model.FlightDuration{
				TotalMinutes: f.FlightTime,
				Formatted:    utils.FormatDuration(f.FlightTime),
			},
			Stops:          stops,
			Price:          model.PriceInfo{Amount: f.Pricing.Total, Currency: "IDR"},
			AvailableSeats: f.SeatsLeft,
			CabinClass:     strings.ToLower(f.Pricing.FareType),
			Aircraft:       &f.PlaneType,
			Amenities:      []string{}, // Lion JSON has services, but mapping empty for now
			Baggage: model.BaggageInfo{
				CarryOn: f.Services.BaggageAllowance.Cabin,
				Checked: f.Services.BaggageAllowance.Hold,
			},
		})
	}
	time.Sleep(200 * time.Millisecond)
	return result
}
