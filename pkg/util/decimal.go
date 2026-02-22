package util

import (
	"github.com/shopspring/decimal"
)

// ToDecimal converts a string to decimal.Decimal safely.
func ToDecimal(s string) (decimal.Decimal, error) {
	return decimal.NewFromString(s)
}

// MustDecimal converts a string to decimal.Decimal, panics on error.
// Use only in tests or seeding.
func MustDecimal(s string) decimal.Decimal {
	d, err := decimal.NewFromString(s)
	if err != nil {
		panic(err)
	}
	return d
}

// IsPositive returns true if d > 0.
func IsPositive(d decimal.Decimal) bool {
	return d.GreaterThan(decimal.Zero)
}

// IsNonNegative returns true if d >= 0.
func IsNonNegative(d decimal.Decimal) bool {
	return d.GreaterThanOrEqual(decimal.Zero)
}
