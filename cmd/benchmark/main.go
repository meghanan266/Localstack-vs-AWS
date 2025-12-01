package main

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
	"strings"
)

type Metrics struct {
	CacheHitRate  string  `json:"cache_hit_rate"`
	CacheHits     int64   `json:"cache_hits"`
	CacheMisses   int64   `json:"cache_misses"`
	DBQueries     int64   `json:"db_queries"`
	TotalTimeMs   int64   `json:"total_time_ms"`
	CacheTimeMs   int64   `json:"cache_time_ms"`
	DBTimeMs      int64   `json:"db_time_ms"`
	TotalRequests int64   `json:"total_requests"`
}

type BenchmarkResult struct {
	Iteration     int
	CacheHitRate  string
	CacheHits     int64
	CacheMisses   int64
	DBQueries     int64
	TotalTimeMs   int64
	CacheTimeMs   int64
	DBTimeMs      int64
	RequestsPerSec float64
	AvgLatencyMs  float64
}

func main() {
	environment := flag.String("env", "local", "Environment name (local or aws)")
	iterations := flag.Int("iterations", 5, "Number of iterations")
	requests := flag.Int("requests", 100, "Requests per iteration")
	baseURL := flag.String("url", "http://localhost:8080", "Base URL of the API")
	flag.Parse()

	log.Printf("Starting benchmark for %s environment", *environment)
	log.Printf("Iterations: %d, Requests per iteration: %d\n", *iterations, *requests)

	cities := []string{"Boston", "NewYork", "Seattle", "Chicago", "Miami", "Denver", "Portland", "Austin"}
	results := make([]BenchmarkResult, 0, *iterations)

	// Create output file
	timestamp := time.Now().Format("20060102-150405")
	filename := fmt.Sprintf("benchmark-%s-%s.csv", *environment, timestamp)
	file, err := os.Create(filename)
	if err != nil {
		log.Fatalf("Failed to create output file: %v", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write CSV header
	writer.Write([]string{
		"Iteration", "CacheHitRate", "CacheHits", "CacheMisses", "DBQueries",
		"TotalTimeMs", "CacheTimeMs", "DBTimeMs", "RequestsPerSec", "AvgLatencyMs",
	})

	// Run iterations
	for i := 1; i <= *iterations; i++ {
		log.Printf("\n=== Iteration %d/%d ===", i, *iterations)

		// Reset metrics
		resetMetrics(*baseURL)

		// Run load test
		startTime := time.Now()
		latencies := make([]time.Duration, 0, *requests)

		for j := 0; j < *requests; j++ {
			city := cities[j%len(cities)]
			reqStart := time.Now()
			
			resp, err := http.Get(fmt.Sprintf("%s/weather/%s", *baseURL, city))
			if err != nil {
				log.Printf("Request failed: %v", err)
				continue
			}
			resp.Body.Close()
			
			latencies = append(latencies, time.Since(reqStart))

			if (j+1)%20 == 0 {
				log.Printf("  Completed %d/%d requests", j+1, *requests)
			}
		}

		duration := time.Since(startTime)
		rps := float64(*requests) / duration.Seconds()

		// Calculate average latency
		var totalLatency time.Duration
		for _, lat := range latencies {
			totalLatency += lat
		}
		avgLatency := totalLatency / time.Duration(len(latencies))

		// Get metrics
		metrics, err := getMetrics(*baseURL)
		if err != nil {
			log.Printf("Failed to get metrics: %v", err)
			continue
		}

		result := BenchmarkResult{
			Iteration:      i,
			CacheHitRate:   metrics.CacheHitRate,
			CacheHits:      metrics.CacheHits,
			CacheMisses:    metrics.CacheMisses,
			DBQueries:      metrics.DBQueries,
			TotalTimeMs:    metrics.TotalTimeMs,
			CacheTimeMs:    metrics.CacheTimeMs,
			DBTimeMs:       metrics.DBTimeMs,
			RequestsPerSec: rps,
			AvgLatencyMs:   float64(avgLatency.Milliseconds()),
		}

		results = append(results, result)

		// Write to CSV
		writer.Write([]string{
			fmt.Sprintf("%d", result.Iteration),
			result.CacheHitRate,
			fmt.Sprintf("%d", result.CacheHits),
			fmt.Sprintf("%d", result.CacheMisses),
			fmt.Sprintf("%d", result.DBQueries),
			fmt.Sprintf("%d", result.TotalTimeMs),
			fmt.Sprintf("%d", result.CacheTimeMs),
			fmt.Sprintf("%d", result.DBTimeMs),
			fmt.Sprintf("%.2f", result.RequestsPerSec),
			fmt.Sprintf("%.2f", result.AvgLatencyMs),
		})

		log.Printf("  Cache Hit Rate: %s", result.CacheHitRate)
		log.Printf("  Requests/sec: %.2f", result.RequestsPerSec)
		log.Printf("  Avg Latency: %.2fms", result.AvgLatencyMs)

		time.Sleep(1 * time.Second)
	}

	// Print summary
	printSummary(results)
	log.Printf("\nResults saved to: %s", filename)
}

func resetMetrics(baseURL string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, _ := http.NewRequestWithContext(ctx, "POST", baseURL+"/metrics/reset", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("Warning: Failed to reset metrics: %v", err)
		return
	}
	defer resp.Body.Close()
}

func getMetrics(baseURL string) (*Metrics, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, _ := http.NewRequestWithContext(ctx, "GET", baseURL+"/metrics", nil)
	resp, err := http.DefaultClient.Do(req)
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

func printSummary(results []BenchmarkResult) {
	if len(results) == 0 {
		return
	}

	var totalRPS, totalLatency float64
	var totalCacheTime, totalDBTime int64

	for _, r := range results {
		totalRPS += r.RequestsPerSec
		totalLatency += r.AvgLatencyMs
		totalCacheTime += r.CacheTimeMs
		totalDBTime += r.DBTimeMs
	}

	count := float64(len(results))

	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("BENCHMARK SUMMARY")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("Average Requests/sec: %.2f\n", totalRPS/count)
	fmt.Printf("Average Latency: %.2fms\n", totalLatency/count)
	fmt.Printf("Average Cache Time: %.2fms\n", float64(totalCacheTime)/count)
	fmt.Printf("Average DB Time: %.2fms\n", float64(totalDBTime)/count)
	fmt.Printf("Cache vs DB speedup: %.2fx\n", float64(totalDBTime)/float64(totalCacheTime))
	fmt.Println(strings.Repeat("=", 60))
}