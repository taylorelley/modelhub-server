package money

import (
	"errors"
	"fmt"
	"math/big"
)

// Money struct to handle currency values safely
type Money struct {
	amount   int64    // Amount stored in the smallest unit (e.g., cents)
	currency Currency // 3-letter ISO currency code (e.g., "CNY", "USD")
}

// NewMoney creates a new Money instance
func NewMoney(amount int64, currency Currency) (*Money, error) {
	if !isValidCurrency(currency) {
		return nil, errors.New("invalid currency")
	}
	return &Money{
		amount:   amount,
		currency: currency,
	}, nil
}

func (m *Money) validateSameCurrency(other *Money) error {
	if m.currency != other.currency {
		return fmt.Errorf("currency mismatch: %s vs %s", m.currency, other.currency)
	}
	return nil
}

// Add adds another Money value (must have the same currency)
func (m *Money) Add(other *Money) (*Money, error) {
	if err := m.validateSameCurrency(other); err != nil {
		return nil, err
	}
	newAmount := m.amount + other.amount
	return &Money{amount: newAmount, currency: m.currency}, nil
}

// Sub subtracts another Money value (must have the same currency)
func (m *Money) Sub(other *Money) (*Money, error) {
	if err := m.validateSameCurrency(other); err != nil {
		return nil, err
	}
	newAmount := m.amount - other.amount
	return &Money{amount: newAmount, currency: m.currency}, nil
}

// Multiply multiplies the Money amount by a scalar
func (m *Money) Multiply(factor int64) *Money {
	newAmount := m.amount * factor
	return &Money{amount: newAmount, currency: m.currency}
}

// Divide divides the Money amount by a scalar
func (m *Money) Divide(divisor int64) (*Money, error) {
	if divisor == 0 {
		return nil, fmt.Errorf("cannot divide by zero")
	}
	newAmount := m.amount / divisor
	return &Money{amount: newAmount, currency: m.currency}, nil
}

// Format returns the formatted string representation of Money
func (m *Money) Format() string {
	// Convert to the "major" unit (e.g., dollars from cents)
	major := big.NewRat(m.amount, 100)
	return fmt.Sprintf("%s %s", major.FloatString(2), m.currency)
}

// GetAmount returns the amount in the smallest unit (e.g., cents)
func (m *Money) GetAmount() int64 {
	return m.amount
}

// GetCurrency returns the currency code
func (m *Money) GetCurrency() Currency {
	return m.currency
}
