package contracts

import (
	"context"
	"math/big"
	"time"
)

type ProductView struct {
	ProductID                    string
	Name                         string
	Description                  string
	Category                     string
	Status                       string
	BasePriceNumerator           int64
	BasePriceDenominator         int64
	EffectivePriceNumerator      int64
	EffectivePriceDenominator    int64
	DiscountPercentNumerator     int64
	DiscountPercentDenominator   int64
	DiscountStartDate            *time.Time
	DiscountEndDate              *time.Time
	DiscountPercent              *big.Rat
	CreatedAt                    time.Time
	UpdatedAt                    time.Time
	ArchivedAt                   *time.Time
}

type ListProductsFilter struct {
	Category string
	Limit    int32
	Offset   int64
	Now      time.Time
}

type ProductReadModel interface {
	GetByID(ctx context.Context, productID string, now time.Time) (*ProductView, error)
	ListActive(ctx context.Context, filter ListProductsFilter) ([]ProductView, int64, error)
}
