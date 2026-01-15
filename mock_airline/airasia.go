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

type AirAsiaAdapter struct {
	Flights []FlightAirasia
}

type AirasiaResponse struct {
	Status  string          `json:"status"`
	Flights []FlightAirasia `json:"flights"`
}
type FlightAirasia struct {
	FlightCode    string    `json:"flight_code"`
	Airline       string    `json:"airline"`
	FromAirport   string    `json:"from_airport"`
	ToAirport     string    `json:"to_airport"`
	DepartTime    time.Time `json:"depart_time"`
	ArriveTime    time.Time `json:"arrive_time"`
	DurationHours float64   `json:"duration_hours"`
	DirectFlight  bool      `json:"direct_flight"`
	PriceIdr      int       `json:"price_idr"`
	Seats         int       `json:"seats"`
	CabinClass    string    `json:"cabin_class"`
	BaggageNote   string    `json:"baggage_note"`
	Stops         []struct {
		Airport         string `json:"airport"`
		WaitTimeMinutes int    `json:"wait_time_minutes"`
	} `json:"stops,omitempty"`
}

func GetAirasiaFlights() (result []FlightAirasia) {
	ctx := context.Background()
	rdb := redis.NewRedisClient()
	var response AirasiaResponse
	val, err := rdb.Get(ctx, "airasia").Result()
	if err != nil {
		fmt.Print(err)
	}
	json.Unmarshal([]byte(val), &response)
	result = response.Flights
	// fmt.Println(response, "--------response")
	return
}
func GetAirasiaFlightsByFilter(criteria model.SearchCriteria) (response []FlightAirasia) {
	data := GetAirasiaFlights()

	depDate, err := time.Parse("2006-01-02", criteria.DepartureDate)

	if err != nil {
		panic(err)
	}
	fy, fm, fd := depDate.Date()

	for _, f := range data {
		// origin → from_airport
		if f.FromAirport != criteria.Origin {
			continue
		}
		// destination → to_airport

		// departureDate → depart_time (date part only)
		layout := "2006-01-02T15:04:05-07:00" // matches "2025-12-15T04:45:00+07:00"
		depTime, err := time.Parse(layout, f.DepartTime.Format(layout))
		if depTime.Format("2006-01-02") != criteria.DepartureDate {
			continue
		}
		if err != nil {
			fmt.Println("parse error", f.FlightCode, err)
		}

		y, m, d := f.DepartTime.Date()
		if y != fy || m != fm || d != fd {
			continue
		}
		// cabinClass → cabin_class
		// fmt.Println(f.CabinClass, "==cabinclass=", criteria.CabinClass)
		if f.CabinClass != criteria.CabinClass {
			continue
		}
		// passengers → seats
		if f.Seats < criteria.Passengers {
			continue
		}

		//optional filter
		if criteria.MinPrice > 0 && f.PriceIdr < criteria.MinPrice {
			continue
		}
		if criteria.MaxPrice > 0 && f.PriceIdr > criteria.MaxPrice {
			continue
		}

		// Stops criteria
		if criteria.MaxStops != nil && len(f.Stops) > *criteria.MaxStops {
			continue
		}
		duration := int(f.DurationHours * 60) // convert hours to minutes
		if criteria.MinDuration > 0 && duration < criteria.MinDuration {
			continue
		}
		if criteria.MaxDuration > 0 && duration > criteria.MaxDuration {
			continue
		}

		// Departure time window
		if criteria.DepartureAfter != "" || criteria.DepartureBefore != "" {
			depHourMin := f.DepartTime.Hour()*60 + f.DepartTime.Minute()
			if criteria.DepartureAfter != "" {
				h, m := utils.ParseHHMM(criteria.DepartureAfter)
				if depHourMin < h*60+m {
					continue
				}
			}
			if criteria.DepartureBefore != "" {
				h, m := utils.ParseHHMM(criteria.DepartureBefore)
				if depHourMin > h*60+m {
					continue
				}
			}
		}

		// Airline criteria
		if len(criteria.Airlines) > 0 {
			found := false
			for _, code := range criteria.Airlines {
				if strings.EqualFold(f.Airline, code) {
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

func AirasiaParser(flights []FlightAirasia) (result []model.UnifiedFlight) {

	for _, f := range flights {
		flightTime := f.DepartTime
		stops := 0
		if !f.DirectFlight { // boolean field
			stops = len(f.Stops) // len of stops array, or 1 if exists
		}
		result = append(result, model.UnifiedFlight{
			ID:           fmt.Sprintf("%s_AirAsia", f.FlightCode),
			Provider:     "AirAsia",
			Airline:      model.AirlineInfo{Name: "AirAsia", Code: "QZ"},
			FlightNumber: f.FlightCode,
			Departure: model.FlightPoint{
				Airport:   f.FromAirport,
				City:      "Jakarta", // could be mapped from airport
				DateTime:  f.DepartTime.Format("2006-01-02"),
				Timestamp: flightTime.Unix(),
			},
			Arrival: model.FlightPoint{
				Airport:   f.ToAirport,
				City:      "Denpasar",
				DateTime:  f.ArriveTime.Format("2006-01-02"),
				Timestamp: f.ArriveTime.Unix(),
			},
			Duration: model.FlightDuration{
				TotalMinutes: int(f.DurationHours * 60),
				Formatted:    fmt.Sprintf("%.0dh %.0dm", int(f.DurationHours), int((f.DurationHours-float64(int(f.DurationHours)))*60)),
			},
			Stops:          stops,
			Price:          model.PriceInfo{Amount: f.PriceIdr, Currency: "IDR"},
			AvailableSeats: f.Seats,
			CabinClass:     f.CabinClass,
			Aircraft:       nil,
			Amenities:      []string{},
			Baggage: model.BaggageInfo{
				CarryOn: "Cabin baggage only",
				Checked: "Additional fee",
			},
		})
	}
	time.Sleep(150 * time.Millisecond)
	return result
}
