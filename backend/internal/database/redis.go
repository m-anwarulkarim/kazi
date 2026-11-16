package database

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/kazi/delivery-platform/internal/config"
	"github.com/redis/go-redis/v9"
)

type RedisService struct {
	Client *redis.Client
}

func ConnectRedis(cfg *config.Config) (*redis.Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:         cfg.RedisHost,
		Password:     cfg.RedisPassword,
		DB:           cfg.RedisDB,
		PoolSize:     50,
		MinIdleConns: 10,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Printf("⚠️ Redis connection warning: %v", err)
		return rdb, fmt.Errorf("redis ping failed: %w", err)
	}

	log.Println("✅ Redis connected successfully (ready for GEO, Locks & Caching)")
	return rdb, nil
}

func NewRedisService(client *redis.Client) *RedisService {
	return &RedisService{Client: client}
}

const DriverGeoKey = "drivers:live_locations"

func (s *RedisService) GeoAddDriverLocation(ctx context.Context, driverID string, lat, lng float64) error {
	return s.Client.GeoAdd(ctx, DriverGeoKey, &redis.GeoLocation{
		Name:      driverID,
		Longitude: lng,
		Latitude:  lat,
	}).Err()
}

func (s *RedisService) GeoSearchNearbyDrivers(ctx context.Context, lat, lng float64, radiusKm float64, count int) ([]string, error) {
	if count <= 0 {
		count = 10
	}
	locations, err := s.Client.GeoSearch(ctx, DriverGeoKey, &redis.GeoSearchQuery{
		Longitude:  lng,
		Latitude:   lat,
		Radius:     radiusKm,
		RadiusUnit: "km",
		Sort:       "asc",
		Count:      count,
	}).Result()
	if err != nil {
		return nil, err
	}
	return locations, nil
}

// AcquireLock provides Redis distributed lock for order placement and wallet operations
func (s *RedisService) AcquireLock(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	return s.Client.SetNX(ctx, "lock:"+key, "1", ttl).Result()
}

// ReleaseLock frees a distributed lock
func (s *RedisService) ReleaseLock(ctx context.Context, key string) error {
	return s.Client.Del(ctx, "lock:"+key).Err()
}

// SetJSON caches any struct serialized as JSON
func (s *RedisService) SetJSON(ctx context.Context, key string, val interface{}, ttl time.Duration) error {
	data, err := json.Marshal(val)
	if err != nil {
		return err
	}
	return s.Client.Set(ctx, key, data, ttl).Err()
}

// GetJSON retrieves and deserializes cached struct
func (s *RedisService) GetJSON(ctx context.Context, key string, dest interface{}) error {
	data, err := s.Client.Get(ctx, key).Bytes()
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}
