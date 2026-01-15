package handlers

import (
	mockairline "bookcabin/mock_airline"
	"bookcabin/model"
	"bookcabin/redis"
	"bookcabin/utils"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func GetFlights(c *gin.Context) {

	c.JSON(http.StatusOK, gin.H{
		"data": "setdata",
	})
}

func SearchFlightsHandler(c *gin.Context) {
	var flights []model.UnifiedFlight
	var filter model.SearchCriteria
	rdb := redis.NewRedisClient()
	if err := c.ShouldBindJSON(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	key := redis.RedisKeyFromFilter(filter)

	var cachedResponse model.SearchResponse
	hit, err := redis.GetCachedResult(rdb, key, &cachedResponse)
	if err != nil {
		fmt.Println(err)
	}
	if hit {
		cachedResponse.Metadata.CacheHit = true
		c.JSON(200, cachedResponse)
		return
	}

	providers := 0
	start := time.Now()
	airasiaFlights := mockairline.GetAirasiaFlightsByFilter(filter)
	result := mockairline.AirasiaParser(airasiaFlights)
	if len(result) > 0 {
		providers++
	}
	flights = append(flights, result...)

	batikFlights := mockairline.GetBatikFlightsByFilter(filter)
	batikResult := mockairline.Batikparser(batikFlights)
	flights = append(flights, batikResult...)
	if len(batikResult) > 0 {
		providers++
	}

	garudaFlights := mockairline.GetGarudaFlightsByFilter(filter)
	garudaResult := mockairline.GarudaParser(garudaFlights)
	if len(garudaResult) > 0 {
		providers++
	}
	flights = append(flights, garudaResult...)

	lionFlight := mockairline.GetLionFlightsByFilter(filter)
	lionResult := mockairline.LionParser(lionFlight)
	if len(lionResult) > 0 {
		providers++
	}
	flights = append(flights, lionResult...)
	mockairline.SortFlights(flights, filter.SortBy, filter.SortOrder)
	// Build metadata
	metadata := model.SearchMetadata{
		TotalResults:       len(flights),
		ProvidersQueried:   providers,
		ProvidersSucceeded: providers, // simple example
		ProvidersFailed:    0,
		SearchTimeMs:       int(time.Since(start).Milliseconds()),
		CacheHit:           false,
	}

	// Response
	// bt, err := json.Marshal(filter)
	// if err != nil {
	// 	fmt.Println(err)
	// }
	// response.sea
	response := model.SearchResponse{
		SearchCriteria: filter,
		Metadata:       metadata,
		Flights:        flights,
	}

	redis.CacheResult(rdb, key, response, time.Duration(utils.TTL)*time.Minute)
	c.JSON(http.StatusOK, response)
}

func GetAirasiaFlights(c *gin.Context) {
	resp := mockairline.GetAirasiaFlights()
	c.JSON(http.StatusOK, gin.H{
		"data": resp,
	})
}

func GetAirasiaFlightsfilter(c *gin.Context) {
	var filter model.SearchCriteria

	if err := c.ShouldBindJSON(&filter); err != nil {
		c.JSON(400, gin.H{"error": "invalid request body"})
		return
	}

	results := mockairline.GetAirasiaFlightsByFilter(filter)

	c.JSON(200, gin.H{
		"status":  "ok",
		"flights": results,
	})

}

func GetBatikFlights(c *gin.Context) {
	resp := mockairline.GetBatikFlights()
	c.JSON(http.StatusOK, gin.H{
		"data": resp,
	})
}

func GetBatikFlightsfilter(c *gin.Context) {
	var filter model.SearchCriteria

	if err := c.ShouldBindJSON(&filter); err != nil {
		c.JSON(400, gin.H{"error": "invalid request body"})
		return
	}

	results := mockairline.GetBatikFlightsByFilter(filter)

	c.JSON(200, gin.H{
		"status":  "ok",
		"flights": results,
	})

}

func GetGarudaFlights(c *gin.Context) {
	resp := mockairline.GetGarudaFlights()
	c.JSON(http.StatusOK, gin.H{
		"data": resp,
	})
}

func GetGarudaFlightsfilter(c *gin.Context) {
	var filter model.SearchCriteria

	if err := c.ShouldBindJSON(&filter); err != nil {
		c.JSON(400, gin.H{"error": "invalid request body"})
		return
	}

	results := mockairline.GetGarudaFlightsByFilter(filter)

	c.JSON(200, gin.H{
		"status":  "ok",
		"flights": results,
	})

}

func GetLionFlights(c *gin.Context) {
	resp := mockairline.GetLionFlights()
	c.JSON(http.StatusOK, gin.H{
		"data": resp,
	})
}

func GetLionFlightsfilter(c *gin.Context) {
	var filter model.SearchCriteria

	if err := c.ShouldBindJSON(&filter); err != nil {
		c.JSON(400, gin.H{"error": "invalid request body"})
		return
	}

	results := mockairline.GetLionFlightsByFilter(filter)

	c.JSON(200, gin.H{
		"status":  "ok",
		"flights": results,
	})

}
