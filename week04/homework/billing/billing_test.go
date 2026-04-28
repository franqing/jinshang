package main

import (
	"math"
	"testing"
	"time"
)

func almostEqual(a, b float64) bool {
	const epsilon = 1e-9
	return math.Abs(a-b) < epsilon
}

func TestCalculateBaseFee(t *testing.T) {
	tests := []struct {
		name     string
		usage    float64
		expected float64
	}{
		{
			name:     "tier1_zero_usage",
			usage:    0,
			expected: 0,
		},
		{
			name:     "tier1_normal",
			usage:    150,
			expected: 75,
		},
		{
			name:     "tier1_boundary",
			usage:    200,
			expected: 100,
		},
		{
			name:     "tier2_small_over",
			usage:    250,
			expected: 140,
		},
		{
			name:     "tier2_boundary",
			usage:    400,
			expected: 260,
		},
		{
			name:     "tier3_case",
			usage:    500,
			expected: 380,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calculateBaseFee(tt.usage)
			if !almostEqual(got, tt.expected) {
				t.Fatalf("calculateBaseFee(%v) = %v, want %v", tt.usage, got, tt.expected)
			}
		})
	}
}

func TestIsPeakHour(t *testing.T) {
	tests := []struct {
		name     string
		timeStr  string
		expected bool
	}{
		{"before_peak", "07:59", false},
		{"peak_start", "08:00", true},
		{"peak_mid", "14:00", true},
		{"peak_end_boundary", "21:59", true},
		{"valley_start", "22:00", false},
		{"midnight", "00:00", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsed, err := time.Parse("15:04", tt.timeStr)
			if err != nil {
				t.Fatalf("time parse failed: %v", err)
			}
			got := isPeakHour(parsed)
			if got != tt.expected {
				t.Fatalf("isPeakHour(%s) = %v, want %v", tt.timeStr, got, tt.expected)
			}
		})
	}
}

func TestCalculateFinalFee(t *testing.T) {
	tests := []struct {
		name     string
		usage    float64
		timeStr  string
		expected float64
	}{
		{
			name:     "peak_hour_case",
			usage:    400,
			timeStr:  "14:00",
			expected: 286,
		},
		{
			name:     "valley_hour_case",
			usage:    400,
			timeStr:  "23:00",
			expected: 208,
		},
		{
			name:     "tier3_peak",
			usage:    500,
			timeStr:  "09:00",
			expected: 418,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsed, err := time.Parse("15:04", tt.timeStr)
			if err != nil {
				t.Fatalf("time parse failed: %v", err)
			}
			got := calculateFinalFee(tt.usage, parsed)
			if !almostEqual(got, tt.expected) {
				t.Fatalf("calculateFinalFee(%v, %s) = %v, want %v", tt.usage, tt.timeStr, got, tt.expected)
			}
		})
	}
}
