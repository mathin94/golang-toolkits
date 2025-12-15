package number

import (
	"fmt"
	"math"
	"strconv"
)

// ToInt converts a string to int with default value on error
//
// Example:
//
//	result := number.ToInt("123", 0) // 123
//	result := number.ToInt("abc", 0) // 0
func ToInt(s string, defaultValue int) int {
	i, err := strconv.Atoi(s)
	if err != nil {
		return defaultValue
	}
	return i
}

// ToInt64 converts a string to int64 with default value on error
func ToInt64(s string, defaultValue int64) int64 {
	i, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return defaultValue
	}
	return i
}

// ToFloat64 converts a string to float64 with default value on error
func ToFloat64(s string, defaultValue float64) float64 {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return defaultValue
	}
	return f
}

// Round rounds a float64 to the specified decimal places
//
// Example:
//
//	result := number.Round(3.14159, 2) // 3.14
func Round(value float64, decimals int) float64 {
	shift := math.Pow(10, float64(decimals))
	return math.Round(value*shift) / shift
}

// Ceil rounds a float64 up to the specified decimal places
func Ceil(value float64, decimals int) float64 {
	shift := math.Pow(10, float64(decimals))
	return math.Ceil(value*shift) / shift
}

// Floor rounds a float64 down to the specified decimal places
func Floor(value float64, decimals int) float64 {
	shift := math.Pow(10, float64(decimals))
	return math.Floor(value*shift) / shift
}

// Abs returns the absolute value
func Abs(value int) int {
	if value < 0 {
		return -value
	}
	return value
}

// AbsFloat64 returns the absolute value of a float64
func AbsFloat64(value float64) float64 {
	return math.Abs(value)
}

// Min returns the minimum of two integers
func Min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Max returns the maximum of two integers
func Max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Clamp restricts a value to be within a specified range
//
// Example:
//
//	result := number.Clamp(15, 10, 20) // 15
//	result := number.Clamp(5, 10, 20)  // 10
//	result := number.Clamp(25, 10, 20) // 20
func Clamp(value, min, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

// InRange checks if a value is within a range (inclusive)
func InRange(value, min, max int) bool {
	return value >= min && value <= max
}

// FormatWithCommas formats a number with comma separators
//
// Example:
//
//	result := number.FormatWithCommas(1234567) // "1,234,567"
func FormatWithCommas(n int) string {
	in := strconv.Itoa(n)
	out := make([]byte, len(in)+(len(in)-1)/3)
	
	if n < 0 {
		in = in[1:]
		out[0] = '-'
	}

	for i, j, k := len(in)-1, len(out)-1, 0; ; i, j = i-1, j-1 {
		out[j] = in[i]
		if i == 0 {
			return string(out)
		}
		if k++; k == 3 {
			j, k = j-1, 0
			out[j] = ','
		}
	}
}

// Percentage calculates the percentage of a value relative to a total
//
// Example:
//
//	result := number.Percentage(25, 100) // 25.0
func Percentage(value, total float64) float64 {
	if total == 0 {
		return 0
	}
	return (value / total) * 100
}

// PercentageChange calculates the percentage change between old and new values
func PercentageChange(oldValue, newValue float64) float64 {
	if oldValue == 0 {
		return 0
	}
	return ((newValue - oldValue) / oldValue) * 100
}

// FormatFloat formats a float with specified decimal places
func FormatFloat(value float64, decimals int) string {
	return fmt.Sprintf("%."+strconv.Itoa(decimals)+"f", value)
}

// IsEven checks if a number is even
func IsEven(n int) bool {
	return n%2 == 0
}

// IsOdd checks if a number is odd
func IsOdd(n int) bool {
	return n%2 != 0
}

// Sum returns the sum of a slice of integers
func Sum(numbers []int) int {
	total := 0
	for _, n := range numbers {
		total += n
	}
	return total
}

// Average returns the average of a slice of integers
func Average(numbers []int) float64 {
	if len(numbers) == 0 {
		return 0
	}
	return float64(Sum(numbers)) / float64(len(numbers))
}
