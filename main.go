package main

import (
	"bookcabin/handlers"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func main() {

	Loader()
	r := gin.Default()

	r.GET("/flights", handlers.GetFlights)
	r.POST("/flights", handlers.SearchFlightsHandler)

	r.GET("/airasia", handlers.GetAirasiaFlights)
	r.POST("/airasia", handlers.GetAirasiaFlightsfilter)

	r.GET("/batik", handlers.GetBatikFlights)
	r.POST("/batik", handlers.GetBatikFlightsfilter)

	r.GET("/garuda", handlers.GetGarudaFlights)
	r.POST("/garuda", handlers.GetGarudaFlightsfilter)

	r.GET("/lion", handlers.GetLionFlights)
	r.POST("/lion", handlers.GetLionFlightsfilter)

	r.Run(":8080")
}

func Loader() {
	ctx := context.Background()

	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	files := []string{
		"data_mock/airasia.json",
		"data_mock/batik.json",
		"data_mock/garuda.json",
		"data_mock/lion.json",
	}

	for _, filePath := range files {
		data, err := os.ReadFile(filePath)
		if err != nil {
			panic(err)
		}

		base := filepath.Base(filePath)
		keyName := strings.TrimSuffix(base, ".json")
		err = rdb.Set(ctx, keyName, data, 0).Err()
		if err != nil {
			panic(err)
		}
	}

	fmt.Println("All JSON files stored in Redis 👍")
}
