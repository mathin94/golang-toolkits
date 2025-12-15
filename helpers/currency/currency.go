package currency

import (
	"fmt"
	"math"
	"strings"
)

// Currency represents a currency code (ISO 4217)
type Currency string

const (
	USD Currency = "USD"
	EUR Currency = "EUR"
	GBP Currency = "GBP"
	JPY Currency = "JPY"
	CNY Currency = "CNY"
	INR Currency = "INR"
	IDR Currency = "IDR"
)

// CurrencySymbols maps currency codes to their symbols
var CurrencySymbols = map[Currency]string{
	USD: "$",
	EUR: "€",
	GBP: "£",
	JPY: "¥",
	CNY: "¥",
	INR: "₹",
	IDR: "Rp",
}

// Format formats an amount with the currency symbol
//
// Example:
//
//	result := currency.Format(1234.56, currency.USD) // "$1,234.56"
func Format(amount float64, curr Currency) string {
	symbol := CurrencySymbols[curr]
	if symbol == "" {
		symbol = string(curr)
	}

	// Round to 2 decimal places
	amount = math.Round(amount*100) / 100

	// Format with commas
	intPart := int64(amount)
	decPart := int64(math.Round((amount - float64(intPart)) * 100))

	intStr := formatWithCommas(intPart)

	return fmt.Sprintf("%s%s.%02d", symbol, intStr, decPart)
}

// FormatWithoutSymbol formats an amount without the currency symbol
//
// Example:
//
//	result := currency.FormatWithoutSymbol(1234.56) // "1,234.56"
func FormatWithoutSymbol(amount float64) string {
	amount = math.Round(amount*100) / 100
	intPart := int64(amount)
	decPart := int64(math.Round((amount - float64(intPart)) * 100))
	intStr := formatWithCommas(intPart)
	return fmt.Sprintf("%s.%02d", intStr, decPart)
}

// ToCents converts a currency amount to cents (minor units)
//
// Example:
//
//	result := currency.ToCents(12.34) // 1234
func ToCents(amount float64) int64 {
	return int64(math.Round(amount * 100))
}

// FromCents converts cents to a currency amount
//
// Example:
//
//	result := currency.FromCents(1234) // 12.34
func FromCents(cents int64) float64 {
	return float64(cents) / 100.0
}

// Convert converts an amount from one currency to another using an exchange rate
//
// Example:
//
//	result := currency.Convert(100, currency.USD, currency.EUR, 0.85) // 85.0
func Convert(amount float64, from, to Currency, exchangeRate float64) float64 {
	return math.Round(amount*exchangeRate*100) / 100
}

// Round rounds a currency amount to 2 decimal places
func Round(amount float64) float64 {
	return math.Round(amount*100) / 100
}

// Add adds two currency amounts with proper rounding
func Add(a, b float64) float64 {
	return Round(a + b)
}

// Subtract subtracts two currency amounts with proper rounding
func Subtract(a, b float64) float64 {
	return Round(a - b)
}

// Multiply multiplies a currency amount by a factor
func Multiply(amount, factor float64) float64 {
	return Round(amount * factor)
}

// Divide divides a currency amount by a divisor
func Divide(amount, divisor float64) float64 {
	if divisor == 0 {
		return 0
	}
	return Round(amount / divisor)
}

// CalculateTax calculates tax amount based on percentage
//
// Example:
//
//	result := currency.CalculateTax(100, 10) // 10.0 (10% tax)
func CalculateTax(amount, taxPercentage float64) float64 {
	return Round(amount * (taxPercentage / 100))
}

// CalculateDiscount calculates discount amount
//
// Example:
//
//	result := currency.CalculateDiscount(100, 20) // 20.0 (20% discount)
func CalculateDiscount(amount, discountPercentage float64) float64 {
	return Round(amount * (discountPercentage / 100))
}

// ApplyDiscount applies discount to an amount
func ApplyDiscount(amount, discountPercentage float64) float64 {
	discount := CalculateDiscount(amount, discountPercentage)
	return Subtract(amount, discount)
}

// SplitAmount splits an amount into equal parts
//
// Example:
//
//	result := currency.SplitAmount(100, 3) // [33.33, 33.33, 33.34]
func SplitAmount(amount float64, parts int) []float64 {
	if parts <= 0 {
		return []float64{}
	}

	result := make([]float64, parts)
	perPart := amount / float64(parts)
	roundedPerPart := Round(perPart)

	for i := 0; i < parts-1; i++ {
		result[i] = roundedPerPart
	}

	// Last part gets the remainder to ensure total is exact
	total := roundedPerPart * float64(parts-1)
	result[parts-1] = Round(amount - total)

	return result
}

// Helper function to format integer with commas
func formatWithCommas(n int64) string {
	if n < 0 {
		return "-" + formatWithCommas(-n)
	}

	str := fmt.Sprintf("%d", n)
	if len(str) <= 3 {
		return str
	}

	var result strings.Builder
	mod := len(str) % 3
	if mod > 0 {
		result.WriteString(str[:mod])
		if len(str) > mod {
			result.WriteString(",")
		}
	}

	for i := mod; i < len(str); i += 3 {
		if i > mod {
			result.WriteString(",")
		}
		result.WriteString(str[i : i+3])
	}

	return result.String()
}
