package main

import (
	"testing"
)

func TestProbeHTTP(t *testing.T) {
	// Test successful HTTP
	success, status, body, err := probeHTTP("https://httpbin.org/status/200", 5)
	if !success || err != nil {
		t.Errorf("Expected success, got %v, %v", success, err)
	}
	if status != "200 OK" {
		t.Errorf("Expected '200 OK', got %s", status)
	}
	if body != "" {
		t.Errorf("Expected empty body, got %s", body)
	}

	// Test failure
	success, _, _, err = probeHTTP("https://not-exist-domain-123.com", 1)
	if success || err == nil {
		t.Errorf("Expected failure, got %v, %v", success, err)
	}
}

func TestProbeTCP(t *testing.T) {
	// Test successful TCP (assuming localhost:22 is SSH)
	success, response, err := probeTCP("8.8.8.8:53", 5) // DNS server
	if !success || err != nil {
		t.Errorf("Expected success, got %v, %v", success, err)
	}
	if response != "Connected" {
		t.Errorf("Expected 'Connected', got %s", response)
	}

	// Test failure
	success, _, err = probeTCP("localhost:9999", 1)
	if success || err == nil {
		t.Errorf("Expected failure, got %v, %v", success, err)
	}
}

func TestProbe(t *testing.T) {
	target := Target{Name: "Test", URL: "https://httpbin.org/status/200", Expected: "200 OK"}
	results := make(chan Result, 1)
	probe(target, 3, false, results)
	result := <-results
	if !result.Success {
		t.Errorf("Expected success, got %v", result)
	}
}
