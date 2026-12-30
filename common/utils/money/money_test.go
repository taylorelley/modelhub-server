package money

import (
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestNewMoney(t *testing.T) {
	m, err := NewMoney(1000, CurrencyUSD)
	require.NoError(t, err)

	assert.Equal(t, int64(1000), m.GetAmount(), "Amount should be 1000")
	assert.Equal(t, CurrencyUSD, m.GetCurrency(), "Currency should be USD")
}

func TestMoney_Add(t *testing.T) {
	m1, err := NewMoney(1000, CurrencyUSD)
	require.NoError(t, err)
	m2, err := NewMoney(500, CurrencyUSD)
	require.NoError(t, err)

	// Test valid addition
	result, err := m1.Add(m2)
	require.NoError(t, err)
	assert.Equal(t, int64(1500), result.GetAmount(), "Addition result should be 1500")
	assert.Equal(t, CurrencyUSD, result.GetCurrency(), "Currency should remain USD")

	// Test currency mismatch
	m3, _ := NewMoney(1000, CurrencyGBP)
	_, err = m1.Add(m3)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "currency mismatch", "Error should indicate currency mismatch")
}

func TestMoney_Sub(t *testing.T) {
	m1, er := NewMoney(1000, CurrencyUSD)
	require.NoError(t, er)
	m2, er := NewMoney(500, CurrencyUSD)
	require.NoError(t, er)

	// Test valid subtraction
	result, err := m1.Sub(m2)
	require.NoError(t, err)
	assert.Equal(t, int64(500), result.GetAmount(), "Subtraction result should be 500")
	assert.Equal(t, CurrencyUSD, result.GetCurrency(), "Currency should remain USD")

	// Test negative result
	result, err = m2.Sub(m1)
	require.NoError(t, err)
	assert.Equal(t, int64(-500), result.GetAmount(), "Result should be -500")
	assert.Equal(t, CurrencyUSD, result.GetCurrency(), "Currency should remain USD")

	// Test currency mismatch
	m3, _ := NewMoney(1000, CurrencyGBP)
	_, err = m1.Sub(m3)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "currency mismatch", "Error should indicate currency mismatch")
}

func TestMoney_Multiply(t *testing.T) {
	m, _ := NewMoney(1000, CurrencyUSD)

	// Test valid multiplication
	result := m.Multiply(3)
	assert.Equal(t, int64(3000), result.GetAmount(), "Multiplication result should be 3000")
	assert.Equal(t, CurrencyUSD, result.GetCurrency(), "Currency should remain USD")

	// Test multiplication by zero
	result = m.Multiply(0)
	assert.Equal(t, int64(0), result.GetAmount(), "Multiplication result should be 0")
	assert.Equal(t, CurrencyUSD, result.GetCurrency(), "Currency should remain USD")

	// Test multiplication by negative number
	result = m.Multiply(-2)
	assert.Equal(t, int64(-2000), result.GetAmount(), "Multiplication result should be -2000")
	assert.Equal(t, CurrencyUSD, result.GetCurrency(), "Currency should remain USD")
}

func TestMoney_Divide(t *testing.T) {
	m, _ := NewMoney(1000, CurrencyUSD)

	// Test valid division
	result, err := m.Divide(2)
	require.NoError(t, err)
	assert.Equal(t, int64(500), result.GetAmount(), "Division result should be 500")
	assert.Equal(t, CurrencyUSD, result.GetCurrency(), "Currency should remain USD")

	// Test division by zero
	_, err = m.Divide(0)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cannot divide by zero", "Error should indicate division by zero")

	// Test division resulting in fractional values (rounding handled)
	result, err = m.Divide(3)
	require.NoError(t, err)
	assert.Equal(t, int64(333), result.GetAmount(), "Division result should truncate towards zero")
	assert.Equal(t, CurrencyUSD, result.GetCurrency(), "Currency should remain USD")
}

func TestMoney_Format(t *testing.T) {
	m, _ := NewMoney(123456, CurrencyUSD)
	assert.Equal(t, "1234.56 USD", m.Format(), "Formatted string should match '1234.56 USD'")

	m, _ = NewMoney(-789, CurrencyGBP) // -7.89 dollars
	assert.Equal(t, "-7.89 GBP", m.Format(), "Formatted string should match '-7.89 GBP'")

	m, _ = NewMoney(0, CurrencyEUR) // 0 euros
	assert.Equal(t, "0.00 EUR", m.Format(), "Formatted string should match '0.00 EUR'")
}
