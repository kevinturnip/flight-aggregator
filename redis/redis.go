package redis

import (
	"bookcabin/model"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()

func NewRedisClient() *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		DB:   0,
	})
}

func RedisKeyFromFilter(filter model.SearchCriteria) string {
	b, _ := json.Marshal(filter)
	hash := sha256.Sum256(b)
	return "flights:" + hex.EncodeToString(hash[:])
}

func CacheResult(rdb *redis.Client, key string, data interface{}, ttl time.Duration) error {
	b, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return rdb.Set(ctx, key, b, ttl).Err()
}

func GetCachedResult(rdb *redis.Client, key string, dest interface{}) (bool, error) {
	val, err := rdb.Get(ctx, key).Result()
	if err == redis.Nil {
		return false, nil // cache miss
	} else if err != nil {
		return false, err
	}
	return true, json.Unmarshal([]byte(val), dest)
}
