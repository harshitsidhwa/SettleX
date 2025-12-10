package util

import (
	"math"
)

func RoundToTwoDecimals(val float64) float64 {
	return math.Round(val*100) / 100
}

// FloatEquals checks if two floats are approximately equal (within epsilon)
func FloatEquals(a, b, epsilon float64) bool {
	return math.Abs(a-b) < epsilon
}
