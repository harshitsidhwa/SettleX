package util

import (
	"testing"
)

func TestRoundToTwoDecimals(t *testing.T) {
	tests := []struct {
		name     string
		input    float64
		expected float64
	}{
		{"Round up", 123.456, 123.46},
		{"Round down", 123.454, 123.45},
		{"No rounding needed", 123.45, 123.45},
		{"Negative round up", -123.456, -123.46},
		{"Negative round down", -123.454, -123.45},
		{"Zero", 0.0, 0.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := RoundToTwoDecimals(tt.input)
			if result != tt.expected {
				t.Errorf("RoundToTwoDecimals(%f) = %f; want %f", tt.input, result, tt.expected)
			}
		})
	}
}

func TestFloatEquals(t *testing.T) {
	tests := []struct {
		name     string
		a        float64
		b        float64
		epsilon  float64
		expected bool
	}{
		{"Exactly equal", 1.0, 1.0, 0.01, true},
		{"Within epsilon", 1.001, 1.002, 0.01, true},
		{"Outside epsilon", 1.001, 1.02, 0.01, false},
		{"Negative within epsilon", -1.001, -1.002, 0.01, true},
		{"Different signs", 1.0, -1.0, 0.01, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FloatEquals(tt.a, tt.b, tt.epsilon)
			if result != tt.expected {
				t.Errorf("FloatEquals(%f, %f, %f) = %t; want %t", tt.a, tt.b, tt.epsilon, result, tt.expected)
			}
		})
	}
}
