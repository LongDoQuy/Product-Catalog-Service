package domain

import (
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMoney_CalculateDiscountWithBigRat(t *testing.T) {
	price, err := NewMoney(1999, 100)
	require.NoError(t, err)

	discount := big.NewRat(20, 100)
	multiplier := new(big.Rat).Sub(big.NewRat(1, 1), discount)
	finalPrice, err := price.Mul(multiplier)
	require.NoError(t, err)

	expected := big.NewRat(15992, 1000)
	assert.Equal(t, 0, expected.Cmp(finalPrice.Amount()))
}

func TestDiscount_ValidatePeriod(t *testing.T) {
	start := time.Now().UTC()
	end := start.Add(1 * time.Hour)

	discount, err := NewDiscount(big.NewRat(15, 100), start, end)
	require.NoError(t, err)
	assert.True(t, discount.IsValidAt(start.Add(30*time.Minute)))
	assert.False(t, discount.IsValidAt(start.Add(-1*time.Minute)))
	assert.False(t, discount.IsValidAt(end.Add(1*time.Minute)))
}

func TestProduct_StateTransitions(t *testing.T) {
	now := time.Now().UTC()
	price := MustMoney(1000, 100)

	product, err := NewProduct("p1", "Name", "Description", "Category", price, now)
	require.NoError(t, err)
	assert.Equal(t, ProductStatusInactive, product.Status())

	err = product.Activate(now.Add(1 * time.Minute))
	require.NoError(t, err)
	assert.Equal(t, ProductStatusActive, product.Status())

	err = product.Deactivate(now.Add(2 * time.Minute))
	require.NoError(t, err)
	assert.Equal(t, ProductStatusInactive, product.Status())
}

func TestProduct_CannotApplyDiscountWhenInactive(t *testing.T) {
	now := time.Now().UTC()
	price := MustMoney(1000, 100)

	product, err := NewProduct("p1", "Name", "Description", "Category", price, now)
	require.NoError(t, err)

	discount, err := NewDiscount(big.NewRat(10, 100), now.Add(-time.Minute), now.Add(time.Hour))
	require.NoError(t, err)

	err = product.ApplyDiscount(discount, now)
	assert.ErrorIs(t, err, ErrProductNotActive)
}
