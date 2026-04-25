package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

type Target struct {
	Name       string `json:"name"`
	URL        string `json:"url,omitempty"`
	Addr       string `json:"addr,omitempty"`
	Expected   string `json:"expected,omitempty"`
	RetryCount int    `json:"retry_count,omitempty"`
}

type Result struct {
	Target       Target
	Success      bool
	ResponseTime time.Duration
	Error        string
}

func main() {
	configPath := flag.String("config", "config.json", "Path to config file")
	timeout := flag.Int("timeout", 3, "Timeout in seconds")
	verbose := flag.Bool("v", false, "Verbose mode")
	flag.Parse()

	// Read config
	file, err := os.Open(*configPath)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var targets []Target
	if err := json.NewDecoder(file).Decode(&targets); err != nil {
		log.Fatal(err)
	}

	// Channel for results
	results := make(chan Result, len(targets))

	// Wait group
	var wg sync.WaitGroup

	// Start probes
	for _, target := range targets {
		wg.Add(1)
		go func(t Target) {
			defer wg.Done()
			probe(t, *timeout, *verbose, results)
		}(target)
	}

	// Close channel after all done
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results
	var allResults []Result
	for result := range results {
		allResults = append(allResults, result)
	}

	// Generate report
	generateReport(allResults)
}

func probe(target Target, timeout int, verbose bool, results chan<- Result) {
	// Sleep for 1 second as per requirement
	time.Sleep(1 * time.Second)

	start := time.Now()
	var success bool
	var err error
	var response string
	var status, body string

	for i := 0; i <= target.RetryCount && i <= 3; i++ {
		if target.URL != "" {
			success, status, body, err = probeHTTP(target.URL, timeout)
			if success {
				if target.Expected == "Contains \"Go\"" {
					response = body
				} else {
					response = status
				}
			}
		} else if target.Addr != "" {
			success, response, err = probeTCP(target.Addr, timeout)
		} else {
			err = fmt.Errorf("no url or addr")
		}
		if success || i == target.RetryCount {
			break
		}
		if verbose {
			fmt.Printf("Retry %d for %s\n", i+1, target.Name)
		}
	}

	duration := time.Since(start)

	result := Result{
		Target:       target,
		Success:      success,
		ResponseTime: duration,
	}

	if !success {
		result.Error = err.Error()
	} else if target.Expected != "" {
		if strings.HasPrefix(target.Expected, "Contains ") {
			content := strings.Trim(strings.TrimPrefix(target.Expected, "Contains "), "\"")
			if !strings.Contains(response, content) {
				result.Success = false
				result.Error = "Expected content not found"
			}
		} else if !strings.Contains(response, target.Expected) {
			result.Success = false
			result.Error = "Expected response not matched"
		}
	}

	if verbose {
		status := "SUCCESS"
		if !result.Success {
			status = "FAILED"
		}
		fmt.Printf("%s: %s (%v)\n", target.Name, status, duration)
	}

	results <- result
}

func probeHTTP(url string, timeout int) (bool, string, string, error) {
	client := &http.Client{Timeout: time.Duration(timeout) * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return false, "", "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return false, "", "", err
	}

	status := fmt.Sprintf("%d %s", resp.StatusCode, http.StatusText(resp.StatusCode))
	return true, status, string(body), nil
}

func probeTCP(addr string, timeout int) (bool, string, error) {
	conn, err := net.DialTimeout("tcp", addr, time.Duration(timeout)*time.Second)
	if err != nil {
		return false, "", err
	}
	conn.Close()
	return true, "Connected", nil
}

func generateReport(results []Result) {
	total := len(results)
	successCount := 0
	var times []time.Duration
	var slowest Result

	for _, r := range results {
		if r.Success {
			successCount++
		}
		times = append(times, r.ResponseTime)
		if r.ResponseTime > slowest.ResponseTime || slowest.ResponseTime == 0 {
			slowest = r
		}
	}

	successRate := float64(successCount) / float64(total) * 100

	// Calculate min, max, avg
	var min, max, sum time.Duration
	if len(times) > 0 {
		min = times[0]
		max = times[0]
		for _, t := range times {
			if t < min {
				min = t
			}
			if t > max {
				max = t
			}
			sum += t
		}
	}
	avg := sum / time.Duration(len(times))

	// Generate log file
	now := time.Now().Format("20060102150405")
	filename := fmt.Sprintf("monitor-log-%s.log", now)
	file, err := os.Create(filename)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	writer := bufio.NewWriter(file)

	fmt.Fprintf(writer, "Health Check Report\n")
	fmt.Fprintf(writer, "Total targets: %d\n", total)
	fmt.Fprintf(writer, "Success rate: %.2f%%\n", successRate)
	fmt.Fprintf(writer, "Response time - Min: %v, Avg: %v, Max: %v\n", min, avg, max)
	fmt.Fprintf(writer, "Slowest service: %s (%v)\n", slowest.Target.Name, slowest.ResponseTime)

	fmt.Fprintf(writer, "\nDetailed Results:\n")
	for _, r := range results {
		status := "SUCCESS"
		if !r.Success {
			status = "FAILED"
		}
		fmt.Fprintf(writer, "%s: %s (%v)\n", r.Target.Name, status, r.ResponseTime)
		if !r.Success {
			fmt.Fprintf(writer, "  Error: %s\n", r.Error)
		}
	}

	writer.Flush()
	fmt.Printf("Report generated: %s\n", filename)
}
