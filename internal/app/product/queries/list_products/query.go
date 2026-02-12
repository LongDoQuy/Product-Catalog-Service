package list_products

import (
	"context"
	"strconv"

	"product-catalog-service/internal/app/product/contracts"
	"product-catalog-service/internal/pkg/clock"
)

type Request struct {
	Category  string
	PageSize  int32
	PageToken string
}

type Query struct {
	readModel contracts.ProductReadModel
	clock     clock.Clock
}

func NewQuery(readModel contracts.ProductReadModel, clock clock.Clock) *Query {
	return &Query{readModel: readModel, clock: clock}
}

func (q *Query) Execute(ctx context.Context, req Request) (*ListProductsDTO, error) {
	offset, err := decodeOffset(req.PageToken)
	if err != nil {
		return nil, err
	}

	items, nextOffset, err := q.readModel.ListActive(ctx, contracts.ListProductsFilter{
		Category: req.Category,
		Limit:    req.PageSize,
		Offset:   offset,
		Now:      q.clock.Now(),
	})
	if err != nil {
		return nil, err
	}

	response := &ListProductsDTO{
		Products: make([]ProductItemDTO, 0, len(items)),
	}

	for _, item := range items {
		dto := ProductItemDTO{
			ProductID:   item.ProductID,
			Name:        item.Name,
			Description: item.Description,
			Category:    item.Category,
			Status:      item.Status,
			BasePrice: MoneyDTO{
				Numerator:   item.BasePriceNumerator,
				Denominator: item.BasePriceDenominator,
			},
			EffectivePrice: MoneyDTO{
				Numerator:   item.EffectivePriceNumerator,
				Denominator: item.EffectivePriceDenominator,
			},
			CreatedAt: item.CreatedAt,
			UpdatedAt: item.UpdatedAt,
		}

		if item.DiscountPercent != nil {
			dto.Discount = &DiscountDTO{
				PercentNumerator:   item.DiscountPercentNumerator,
				PercentDenominator: item.DiscountPercentDenominator,
			}
			if item.DiscountStartDate != nil {
				dto.Discount.StartDate = *item.DiscountStartDate
			}
			if item.DiscountEndDate != nil {
				dto.Discount.EndDate = *item.DiscountEndDate
			}
		}

		response.Products = append(response.Products, dto)
	}

	if nextOffset > 0 {
		response.NextPageToken = strconv.FormatInt(nextOffset, 10)
	}

	return response, nil
}

func decodeOffset(pageToken string) (int64, error) {
	if pageToken == "" {
		return 0, nil
	}
	value, err := strconv.ParseInt(pageToken, 10, 64)
	if err != nil {
		return 0, err
	}
	if value < 0 {
		return 0, nil
	}
	return value, nil
}
