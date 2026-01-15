package model

import "time"

// SearchCriteria represents the search parameters for the flight query.
type SearchCriteria struct {
	Origin          string   `json:"origin"`
	Destination     string   `json:"destination"`
	DepartureDate   string   `json:"departureDate"`
	Passengers      int      `json:"passengers"`
	CabinClass      string   `json:"cabinClass"`
	MinPrice        int      `json:"minPrice,omitempty"`        // in IDR
	MaxPrice        int      `json:"maxPrice,omitempty"`        // in IDR
	MaxStops        *int     `json:"maxStops,omitempty"`        // number of stops
	Airlines        []string `json:"airlines,omitempty"`        // filter by airline codes/names
	DepartureAfter  string   `json:"departureAfter,omitempty"`  // "HH:MM"
	DepartureBefore string   `json:"departureBefore,omitempty"` // "HH:MM"
	ArrivalAfter    string   `json:"arrivalAfter,omitempty"`    // "HH:MM"
	ArrivalBefore   string   `json:"arrivalBefore,omitempty"`   // "HH:MM"
	MinDuration     int      `json:"minDuration,omitempty"`     // minutes
	MaxDuration     int      `json:"maxDuration,omitempty"`     // minutes
	SortBy          string   `json:"sortBy,omitempty"`          // "price", "duration", "departure", "arrival"
	SortOrder       string   `json:"sortOrder,omitempty"`       // "asc", "desc"
}
type DateOnly time.Time

type APIResponse struct {
	SearchCriteria SearchCriteria   `json:"search_criteria"`
	Metadata       ResponseMetadata `json:"metadata"`
	Flights        []UnifiedFlight  `json:"flights"`
}

type ResponseMetadata struct {
	TotalResults       int  `json:"total_results"`
	ProvidersQueried   int  `json:"providers_queried"`
	ProvidersSucceeded int  `json:"providers_succeeded"`
	ProvidersFailed    int  `json:"providers_failed"`
	SearchTimeMs       int  `json:"search_time_ms"`
	CacheHit           bool `json:"cache_hit"`
}

type UnifiedFlight struct {
	ID             string         `json:"id"`
	Provider       string         `json:"provider"`
	Airline        AirlineInfo    `json:"airline"`
	FlightNumber   string         `json:"flight_number"`
	Departure      FlightPoint    `json:"departure"`
	Arrival        FlightPoint    `json:"arrival"`
	Duration       FlightDuration `json:"duration"`
	Stops          int            `json:"stops"`
	Price          PriceInfo      `json:"price"`
	AvailableSeats int            `json:"available_seats"`
	CabinClass     string         `json:"cabin_class"`
	Aircraft       *string        `json:"aircraft"` // nullable
	Amenities      []string       `json:"amenities"`
	Baggage        BaggageInfo    `json:"baggage"`
}

type AirlineInfo struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

type FlightPoint struct {
	Airport   string `json:"airport"`
	City      string `json:"city"`
	DateTime  string `json:"datetime"`
	Timestamp int64  `json:"timestamp"`
}

type FlightDuration struct {
	TotalMinutes int    `json:"total_minutes"`
	Formatted    string `json:"formatted"`
}

type PriceInfo struct {
	Amount   int    `json:"amount"`
	Currency string `json:"currency"`
}

type BaggageInfo struct {
	CarryOn string `json:"carry_on"`
	Checked string `json:"checked"`
}

type SearchMetadata struct {
	TotalResults       int  `json:"total_results"`
	ProvidersQueried   int  `json:"providers_queried"`
	ProvidersSucceeded int  `json:"providers_succeeded"`
	ProvidersFailed    int  `json:"providers_failed"`
	SearchTimeMs       int  `json:"search_time_ms"`
	CacheHit           bool `json:"cache_hit"`
}

type SearchResponse struct {
	SearchCriteria SearchCriteria  `json:"search_criteria"`
	Metadata       SearchMetadata  `json:"metadata"`
	Flights        []UnifiedFlight `json:"flights"`
}
