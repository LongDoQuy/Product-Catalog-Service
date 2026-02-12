package services

import (
	"math/big"
	"time"

	"product-catalog-service/internal/app/product/domain"
)

type PricingCalculator struct{}

func NewPricingCalculator() *PricingCalculator {
	return &PricingCalculator{}
}

func (c *PricingCalculator) CalculateEffectivePrice(basePrice *domain.Money, discount *domain.Discount, now time.Time) (*domain.Money, error) {
	if basePrice == nil {
		return nil, domain.ErrInvalidBasePrice
	}

	if discount == nil || !discount.IsValidAt(now) {
		return domain.NewMoneyFromRat(basePrice.Amount())
	}

	multiplier := new(big.Rat).Sub(big.NewRat(1, 1), discount.Percentage())
	return basePrice.Mul(multiplier)
}
