package get_product

import (
	"context"
	"strings"

	"product-catalog-service/internal/app/product/contracts"
	"product-catalog-service/internal/app/product/domain"
	"product-catalog-service/internal/pkg/clock"
)

type Query struct {
	readModel contracts.ProductReadModel
	clock     clock.Clock
}

func NewQuery(readModel contracts.ProductReadModel, clock clock.Clock) *Query {
	return &Query{readModel: readModel, clock: clock}
}

func (q *Query) Execute(ctx context.Context, productID string) (*ProductDTO, error) {
	if strings.TrimSpace(productID) == "" {
		return nil, domain.ErrInvalidProductID
	}

	view, err := q.readModel.GetByID(ctx, productID, q.clock.Now())
	if err != nil {
		return nil, err
	}

	dto := &ProductDTO{
		ProductID:   view.ProductID,
		Name:        view.Name,
		Description: view.Description,
		Category:    view.Category,
		Status:      view.Status,
		BasePrice: MoneyDTO{
			Numerator:   view.BasePriceNumerator,
			Denominator: view.BasePriceDenominator,
		},
		EffectivePrice: MoneyDTO{
			Numerator:   view.EffectivePriceNumerator,
			Denominator: view.EffectivePriceDenominator,
		},
		CreatedAt:  view.CreatedAt,
		UpdatedAt:  view.UpdatedAt,
		ArchivedAt: view.ArchivedAt,
	}

	if view.DiscountPercent != nil {
		dto.Discount = &DiscountDTO{
			PercentNumerator:   view.DiscountPercentNumerator,
			PercentDenominator: view.DiscountPercentDenominator,
		}
		if view.DiscountStartDate != nil {
			dto.Discount.StartDate = *view.DiscountStartDate
		}
		if view.DiscountEndDate != nil {
			dto.Discount.EndDate = *view.DiscountEndDate
		}
	}

	return dto, nil
}
