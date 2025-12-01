package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"time"

	"github.com/meghanan266/weather-cache-system/internal/database"
)

type WeatherResponse struct {
	City        string    `json:"city"`
	Temperature float64   `json:"temperature"`
	Condition   string    `json:"condition"`
	Humidity    int       `json:"humidity"`
	Timestamp   time.Time `json:"timestamp"`
	Source      string    `json:"source"` // "cache" or "database"
}

type Cache interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value interface{}) error
}

type Database interface {
	GetWeather(ctx context.Context, city string) (*database.WeatherData, error)
	PutWeather(ctx context.Context, weather *database.WeatherData) error
}

type Service struct {
	cache    Cache
	database Database
	metrics  *Metrics
}

type Metrics struct {
	CacheHits   int64
	CacheMisses int64
	DBQueries   int64
	TotalTime   time.Duration
	CacheTime   time.Duration
	DBTime      time.Duration
}

func NewService(cache Cache, database Database) *Service {
	return &Service{
		cache:    cache,
		database: database,
		metrics:  &Metrics{},
	}
}

func (s *Service) GetWeather(ctx context.Context, city string) (*WeatherResponse, error) {
	startTime := time.Now()
	cacheKey := fmt.Sprintf("weather:%s", city)

	// Try cache first
	cacheStart := time.Now()
	cached, err := s.cache.Get(ctx, cacheKey)
	s.metrics.CacheTime += time.Since(cacheStart)

	if err == nil && cached != nil {
		var weather WeatherResponse
		if err := json.Unmarshal(cached, &weather); err == nil {
			weather.Source = "cache"
			s.metrics.CacheHits++
			s.metrics.TotalTime += time.Since(startTime)
			return &weather, nil
		}
	}

	// Cache miss - get from database
	s.metrics.CacheMisses++
	dbStart := time.Now()
	dbWeather, err := s.database.GetWeather(ctx, city)
	s.metrics.DBTime += time.Since(dbStart)
	s.metrics.DBQueries++

	if err != nil {
		return nil, fmt.Errorf("database error: %v", err)
	}

	var weather *WeatherResponse

	// If not in database, generate mock data
	if dbWeather == nil {
		dbWeather = s.generateMockWeather(city)
		// Store in database
		if err := s.database.PutWeather(ctx, dbWeather); err != nil {
			return nil, fmt.Errorf("failed to store weather: %v", err)
		}
	}

	// Convert to response
	weather = &WeatherResponse{
		City:        dbWeather.City,
		Temperature: dbWeather.Temperature,
		Condition:   dbWeather.Condition,
		Humidity:    dbWeather.Humidity,
		Timestamp:   dbWeather.Timestamp,
		Source:      "database",
	}

	// Store in cache for next time
	if err := s.cache.Set(ctx, cacheKey, weather); err != nil {
		// Log error but don't fail the request
		fmt.Printf("Warning: failed to cache data: %v\n", err)
	}

	s.metrics.TotalTime += time.Since(startTime)
	return weather, nil
}

func (s *Service) generateMockWeather(city string) *database.WeatherData {
	conditions := []string{"Sunny", "Cloudy", "Rainy", "Snowy", "Windy"}
	
	return &database.WeatherData{
		City:        city,
		Temperature: 15 + rand.Float64()*20, // 15-35°C
		Condition:   conditions[rand.Intn(len(conditions))],
		Humidity:    30 + rand.Intn(50), // 30-80%
		Timestamp:   time.Now(),
	}
}

func (s *Service) GetMetrics() *Metrics {
	return s.metrics
}

func (s *Service) ResetMetrics() {
	s.metrics = &Metrics{}
}