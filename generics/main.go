package main

import "fmt"

type Number interface {
	int64 | float64
}

func main() {
	// Initialize a map for the integer values
	ints := map[string]int64{
		"first":  34,
		"second": 12,
	}

	// Initialize a map for the float values
	floats := map[string]float64{
		"first":  35.98,
		"second": 26.99,
	}

	fmt.Printf("Non-Generic Sums: %v and %v\n", SumInts(ints), SumFloats(floats))

	// Type paramenters mentioned
	fmt.Printf("Generic Sums: %v and %v\n",
		SumIntsOrFloats[string, int64](ints),
		SumIntsOrFloats[string, float64](floats))

	// Type parameters inferred
	fmt.Printf("Generic Sums [Inferred]: %v and %v\n",
		SumIntsOrFloats(ints),
		SumIntsOrFloats(floats))

	// Using constraint
	fmt.Printf("Generic Sums [Constraint]: %v and %v\n",
		SumNumbers(ints),
		SumNumbers(floats))
}

// SumInts add together the values of map
// map of string to int64 values
func SumInts(m map[string]int64) int64 {
	var sum int64
	for _, v := range m {
		sum += v
	}
	return sum
}

// SumFloats add together the values of map
// map of string to float64 values
func SumFloats(m map[string]float64) float64 {
	var sum float64
	for _, v := range m {
		sum += v
	}
	return sum
}

// SumIntsOrFloats sums the values of map
// It supports both int64 and float64 as types for map values
func SumIntsOrFloats[K comparable, V int64 | float64](m map[K]V) V {
	var sum V
	for _, v := range m {
		sum += v
	}
	return sum
}

// SumNumbers sums the values of map
// It supports both integers and floats as map values
func SumNumbers[K comparable, V Number](m map[K]V) V {
	var s V
	for _, v := range m {
		s += v
	}
	return s
}
