package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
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
	environment := flag.String("env", "local", "Environment name")
	iterations := flag.Int("iterations", 5, "Number of iterations")
	baseURL := flag.String("url", "http://localhost:8080", "Base URL")
	flag.Parse()

	log.Printf("Cold cache benchmark for %s environment", *environment)
	log.Printf("Iterations: %d\n", *iterations)

	timestamp := time.Now().Format("20060102-150405")
	filename := fmt.Sprintf("coldbench-%s-%s.csv", *environment, timestamp)
	file, err := os.Create(filename)
	if err != nil {
		log.Fatalf("Failed to create file: %v", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	writer.Write([]string{
		"Iteration", "City", "Source", "LatencyMs",
	})

	cities := []string{"Boston", "NewYork", "Seattle", "Chicago", "Miami", 
		"Denver", "Portland", "Austin", "Phoenix", "Dallas"}

	var totalCacheLatency, totalDBLatency time.Duration
	var cacheCount, dbCount int

	for i := 1; i <= *iterations; i++ {
		log.Printf("\n=== Iteration %d/%d ===", i, *iterations)
		
		// Reset metrics and clear cache by restarting would be ideal,
		// but we'll use unique cities with timestamps
		resetMetrics(*baseURL)

		for _, city := range cities {
			// Add timestamp to make it unique and force cache miss
			uniqueCity := fmt.Sprintf("%s-%d-%d", city, i, time.Now().Unix())
			
			start := time.Now()
			resp, err := http.Get(fmt.Sprintf("%s/weather/%s", *baseURL, uniqueCity))
			latency := time.Since(start)
			
			if err != nil {
				log.Printf("Error: %v", err)
				continue
			}
			
			var result map[string]interface{}
			json.NewDecoder(resp.Body).Decode(&result)
			resp.Body.Close()
			
			source := result["source"].(string)
			
			writer.Write([]string{
				fmt.Sprintf("%d", i),
				city,
				source,
				fmt.Sprintf("%.2f", float64(latency.Milliseconds())),
			})

			if source == "cache" {
				totalCacheLatency += latency
				cacheCount++
			} else {
				totalDBLatency += latency
				dbCount++
			}

			log.Printf("  %s: %s (%.2fms)", city, source, float64(latency.Milliseconds()))
		}

		time.Sleep(500 * time.Millisecond)
	}

	// Print summary
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("COLD CACHE BENCHMARK SUMMARY")
	fmt.Println(strings.Repeat("=", 60))
	
	if dbCount > 0 {
		avgDBLatency := totalDBLatency / time.Duration(dbCount)
		fmt.Printf("Database queries: %d\n", dbCount)
		fmt.Printf("Average DB latency: %.2fms\n", float64(avgDBLatency.Milliseconds()))
	}
	
	if cacheCount > 0 {
		avgCacheLatency := totalCacheLatency / time.Duration(cacheCount)
		fmt.Printf("Cache hits: %d\n", cacheCount)
		fmt.Printf("Average cache latency: %.2fms\n", float64(avgCacheLatency.Milliseconds()))
	}
	
	if dbCount > 0 && cacheCount > 0 {
		speedup := float64(totalDBLatency) / float64(totalCacheLatency)
		fmt.Printf("Cache speedup: %.2fx faster\n", speedup)
	}
	
	fmt.Println(strings.Repeat("=", 60))
	log.Printf("\nResults saved to: %s", filename)
}

func resetMetrics(baseURL string) {
	http.Post(baseURL+"/metrics/reset", "application/json", nil)
}