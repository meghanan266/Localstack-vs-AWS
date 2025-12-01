package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/meghanan266/weather-cache-system/configs"
	"github.com/meghanan266/weather-cache-system/internal/cache"
	"github.com/meghanan266/weather-cache-system/internal/database"
	"github.com/meghanan266/weather-cache-system/internal/weather"
)

type Server struct {
	config  *configs.Config
	service *weather.Service
	router  *mux.Router
}

func main() {
	// Load configuration
	config := configs.LoadConfig()
	log.Printf("Starting server in %s environment on port %s", config.Environment, config.ServerPort)

	// Initialize Redis cache
	log.Println("Connecting to Redis...")
	redisCache, err := cache.NewRedisCache(config.RedisAddr, config.RedisPassword, config.CacheTTL)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	log.Println("Redis connected successfully")

	// Initialize DynamoDB client
	log.Println("Connecting to DynamoDB...")
	var endpoint string
	if config.Environment == "local" {
		endpoint = config.AWSEndpoint
	}
	
	dbClient, err := database.NewDynamoDBClient(endpoint, config.AWSRegion, config.DynamoDBTable)
	if err != nil {
		log.Fatalf("Failed to connect to DynamoDB: %v", err)
	}
	log.Println("DynamoDB connected successfully")

	// Create weather service
	weatherService := weather.NewService(redisCache, dbClient)

	// Create server
	server := &Server{
		config:  config,
		service: weatherService,
		router:  mux.NewRouter(),
	}

	// Setup routes
	server.setupRoutes()

	// Start HTTP server
	addr := fmt.Sprintf(":%s", config.ServerPort)
	log.Printf("Server listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, server.router))
}

func (s *Server) setupRoutes() {
	s.router.HandleFunc("/health", s.healthHandler).Methods("GET")
	s.router.HandleFunc("/weather/{city}", s.getWeatherHandler).Methods("GET")
	s.router.HandleFunc("/metrics", s.metricsHandler).Methods("GET")
	s.router.HandleFunc("/metrics/reset", s.resetMetricsHandler).Methods("POST")
}

func (s *Server) healthHandler(w http.ResponseWriter, r *http.Request) {
	response := map[string]string{
		"status":      "healthy",
		"environment": s.config.Environment,
		"timestamp":   time.Now().Format(time.RFC3339),
	}
	s.respondJSON(w, http.StatusOK, response)
}

func (s *Server) getWeatherHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	city := vars["city"]

	if city == "" {
		s.respondError(w, http.StatusBadRequest, "city parameter is required")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	weatherData, err := s.service.GetWeather(ctx, city)
	if err != nil {
		log.Printf("Error getting weather for %s: %v", city, err)
		s.respondError(w, http.StatusInternalServerError, "failed to get weather data")
		return
	}

	s.respondJSON(w, http.StatusOK, weatherData)
}

func (s *Server) metricsHandler(w http.ResponseWriter, r *http.Request) {
	metrics := s.service.GetMetrics()
	
	cacheHitRate := 0.0
	totalRequests := metrics.CacheHits + metrics.CacheMisses
	if totalRequests > 0 {
		cacheHitRate = float64(metrics.CacheHits) / float64(totalRequests) * 100
	}

	response := map[string]interface{}{
		"cache_hits":      metrics.CacheHits,
		"cache_misses":    metrics.CacheMisses,
		"cache_hit_rate":  fmt.Sprintf("%.2f%%", cacheHitRate),
		"db_queries":      metrics.DBQueries,
		"total_time_ms":   metrics.TotalTime.Milliseconds(),
		"cache_time_ms":   metrics.CacheTime.Milliseconds(),
		"db_time_ms":      metrics.DBTime.Milliseconds(),
		"total_requests":  totalRequests,
	}

	s.respondJSON(w, http.StatusOK, response)
}

func (s *Server) resetMetricsHandler(w http.ResponseWriter, r *http.Request) {
	s.service.ResetMetrics()
	s.respondJSON(w, http.StatusOK, map[string]string{"message": "metrics reset successfully"})
}

func (s *Server) respondJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

func (s *Server) respondError(w http.ResponseWriter, statusCode int, message string) {
	s.respondJSON(w, statusCode, map[string]string{"error": message})
}