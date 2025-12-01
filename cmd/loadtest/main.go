package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"time"
	"strings"
)

type Metrics struct {
	CacheHitRate  string `json:"cache_hit_rate"`
	CacheHits     int64  `json:"cache_hits"`
	CacheMisses   int64  `json:"cache_misses"`
	DBQueries     int64  `json:"db_queries"`
	TotalTimeMs   int64  `json:"total_time_ms"`
	CacheTimeMs   int64  `json:"cache_time_ms"`
	DBTimeMs      int64  `json:"db_time_ms"`
	TotalRequests int64  `json:"total_requests"`
}

func main() {
	requests := flag.Int("requests", 100, "Number of requests to make")
	baseURL := flag.String("url", "http://localhost:8080", "Base URL of the API")
	flag.Parse()

	log.Printf("Starting load test with %d requests...", *requests)
	log.Printf("Target: %s\n", *baseURL)

	cities := []string{"Boston", "NewYork", "Seattle", "Chicago", "Miami", "Denver", "Portland", "Austin"}

	// Reset metrics
	resetMetrics(*baseURL)

	startTime := time.Now()

	// Make requests
	for i := 0; i < *requests; i++ {
		city := cities[i%len(cities)]
		resp, err := http.Get(fmt.Sprintf("%s/weather/%s", *baseURL, city))
		if err != nil {
			log.Printf("Error on request %d: %v", i+1, err)
			continue
		}
		resp.Body.Close()

		if (i+1)%10 == 0 {
			log.Printf("Completed %d requests...", i+1)
		}
	}

	duration := time.Since(startTime)

	log.Printf("\nLoad test completed!")
	log.Printf("Total time: %.2f seconds", duration.Seconds())
	log.Printf("Requests per second: %.2f\n", float64(*requests)/duration.Seconds())

	// Get final metrics
	log.Println("Fetching metrics...")
	metrics, err := getMetrics(*baseURL)
	if err != nil {
		log.Fatalf("Failed to get metrics: %v", err)
	}

	printMetrics(metrics)
}

func resetMetrics(baseURL string) {
	resp, err := http.Post(baseURL+"/metrics/reset", "application/json", nil)
	if err != nil {
		log.Printf("Warning: Failed to reset metrics: %v", err)
		return
	}
	defer resp.Body.Close()
}

func getMetrics(baseURL string) (*Metrics, error) {
	resp, err := http.Get(baseURL + "/metrics")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var metrics Metrics
	if err := json.NewDecoder(resp.Body).Decode(&metrics); err != nil {
		return nil, err
	}

	return &metrics, nil
}

func printMetrics(m *Metrics) {
	fmt.Println("\n" + strings.Repeat("=", 50))
	fmt.Println("METRICS")
	fmt.Println(strings.Repeat("=", 50))
	fmt.Printf("Cache Hit Rate:    %s\n", m.CacheHitRate)
	fmt.Printf("Cache Hits:        %d\n", m.CacheHits)
	fmt.Printf("Cache Misses:      %d\n", m.CacheMisses)
	fmt.Printf("DB Queries:        %d\n", m.DBQueries)
	fmt.Printf("Total Time:        %dms\n", m.TotalTimeMs)
	fmt.Printf("Cache Time:        %dms\n", m.CacheTimeMs)
	fmt.Printf("DB Time:           %dms\n", m.DBTimeMs)
	fmt.Printf("Total Requests:    %d\n", m.TotalRequests)
	fmt.Println(strings.Repeat("=", 50))
}