package get_product

import "time"

type MoneyDTO struct {
	Numerator   int64
	Denominator int64
}

type DiscountDTO struct {
	PercentNumerator   int64
	PercentDenominator int64
	StartDate          time.Time
	EndDate            time.Time
}

type ProductDTO struct {
	ProductID      string
	Name           string
	Description    string
	Category       string
	Status         string
	BasePrice      MoneyDTO
	EffectivePrice MoneyDTO
	Discount       *DiscountDTO
	CreatedAt      time.Time
	UpdatedAt      time.Time
	ArchivedAt     *time.Time
}
