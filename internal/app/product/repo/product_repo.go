package repo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"cloud.google.com/go/spanner"
	"google.golang.org/api/iterator"

	"product-catalog-service/internal/app/product/contracts"
	"product-catalog-service/internal/app/product/domain"
	domainservices "product-catalog-service/internal/app/product/domain/services"
	"product-catalog-service/internal/models/m_outbox"
	"product-catalog-service/internal/models/m_product"
)

type ProductRepo struct {
	client            *spanner.Client
	pricingCalculator *domainservices.PricingCalculator
}

func NewProductRepo(client *spanner.Client) *ProductRepo {
	return &ProductRepo{
		client:            client,
		pricingCalculator: domainservices.NewPricingCalculator(),
	}
}

func (r *ProductRepo) FindByID(ctx context.Context, productID string) (*domain.Product, error) {
	stmt := spanner.Statement{
		SQL: `
			SELECT product_id, name, description, category,
			       base_price_numerator, base_price_denominator,
			       discount_percent, discount_start_date, discount_end_date,
			       status, created_at, updated_at, archived_at
			FROM products
			WHERE product_id = @product_id
			LIMIT 1
		`,
		Params: map[string]interface{}{
			"product_id": productID,
		},
	}

	iter := r.client.Single().Query(ctx, stmt)
	defer iter.Stop()

	row, err := iter.Next()
	if err != nil {
		if errors.Is(err, iterator.Done) {
			return nil, domain.ErrProductNotFound
		}
		return nil, fmt.Errorf("query product: %w", err)
	}

	var data m_product.Data
	if err := row.ToStruct(&data); err != nil {
		return nil, fmt.Errorf("decode product: %w", err)
	}

	return toDomainProduct(&data)
}

func (r *ProductRepo) InsertMut(product *domain.Product) (*spanner.Mutation, error) {
	if product == nil {
		return nil, domain.ErrProductNotFound
	}

	numerator, err := product.BasePrice().NumeratorInt64()
	if err != nil {
		return nil, err
	}
	denominator, err := product.BasePrice().DenominatorInt64()
	if err != nil {
		return nil, err
	}

	data := &m_product.Data{
		ProductID:            product.ID(),
		Name:                 product.Name(),
		Description:          product.Description(),
		Category:             product.Category(),
		BasePriceNumerator:   numerator,
		BasePriceDenominator: denominator,
		Status:               string(product.Status()),
		CreatedAt:            product.CreatedAt(),
		UpdatedAt:            product.UpdatedAt(),
	}

	if product.Discount() != nil {
		data.DiscountPercent = spanner.NullNumeric{
			Numeric: *product.Discount().Percentage(),
			Valid:   true,
		}
		start := product.Discount().StartDate()
		end := product.Discount().EndDate()
		data.DiscountStartDate = &start
		data.DiscountEndDate = &end
	}

	if archivedAt := product.ArchivedAt(); archivedAt != nil {
		copyValue := archivedAt.UTC()
		data.ArchivedAt = &copyValue
	}

	return m_product.InsertMut(data)
}

func (r *ProductRepo) UpdateMut(product *domain.Product) (*spanner.Mutation, error) {
	if product == nil {
		return nil, domain.ErrProductNotFound
	}

	updates := make(map[string]interface{})

	if product.Changes().Dirty(domain.FieldName) {
		updates[m_product.Name] = product.Name()
	}
	if product.Changes().Dirty(domain.FieldDescription) {
		updates[m_product.Description] = product.Description()
	}
	if product.Changes().Dirty(domain.FieldCategory) {
		updates[m_product.Category] = product.Category()
	}
	if product.Changes().Dirty(domain.FieldStatus) {
		updates[m_product.Status] = string(product.Status())
	}
	if product.Changes().Dirty(domain.FieldArchivedAt) {
		updates[m_product.ArchivedAt] = product.ArchivedAt()
	}
	if product.Changes().Dirty(domain.FieldDiscount) {
		if discount := product.Discount(); discount != nil {
			updates[m_product.DiscountPercent] = spanner.NullNumeric{
				Numeric: *discount.Percentage(),
				Valid:   true,
			}
			start := discount.StartDate()
			end := discount.EndDate()
			updates[m_product.DiscountStartDate] = &start
			updates[m_product.DiscountEndDate] = &end
		} else {
			updates[m_product.DiscountPercent] = spanner.NullNumeric{Valid: false}
			updates[m_product.DiscountStartDate] = (*time.Time)(nil)
			updates[m_product.DiscountEndDate] = (*time.Time)(nil)
		}
	}
	if product.Changes().Dirty(domain.FieldUpdatedAt) {
		updates[m_product.UpdatedAt] = product.UpdatedAt()
	}

	if len(updates) == 0 {
		return nil, nil
	}

	return m_product.UpdateMut(product.ID(), updates), nil
}

func (r *ProductRepo) GetByID(ctx context.Context, productID string, now time.Time) (*contracts.ProductView, error) {
	product, err := r.FindByID(ctx, productID)
	if err != nil {
		return nil, err
	}

	return r.toView(product, now)
}

func (r *ProductRepo) ListActive(ctx context.Context, filter contracts.ListProductsFilter) ([]contracts.ProductView, int64, error) {
	limit := int64(filter.Limit)
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	now := filter.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}

	stmt := spanner.Statement{
		SQL: `
			SELECT product_id, name, description, category,
			       base_price_numerator, base_price_denominator,
			       discount_percent, discount_start_date, discount_end_date,
			       status, created_at, updated_at, archived_at
			FROM products
			WHERE status = @status
			  AND archived_at IS NULL
			  AND (@category = '' OR category = @category)
			ORDER BY created_at DESC
			LIMIT @limit
			OFFSET @offset
		`,
		Params: map[string]interface{}{
			"status":   string(domain.ProductStatusActive),
			"category": filter.Category,
			"limit":    limit,
			"offset":   offset,
		},
	}

	iter := r.client.Single().Query(ctx, stmt)
	defer iter.Stop()

	result := make([]contracts.ProductView, 0, int(limit))
	for {
		row, err := iter.Next()
		if err != nil {
			if errors.Is(err, iterator.Done) {
				break
			}
			return nil, 0, fmt.Errorf("list products query: %w", err)
		}

		var data m_product.Data
		if err := row.ToStruct(&data); err != nil {
			return nil, 0, fmt.Errorf("decode list product: %w", err)
		}

		product, err := toDomainProduct(&data)
		if err != nil {
			return nil, 0, err
		}

		view, err := r.toView(product, now)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, *view)
	}

	nextOffset := int64(0)
	if int64(len(result)) == limit {
		nextOffset = offset + limit
	}

	return result, nextOffset, nil
}

func (r *ProductRepo) toView(product *domain.Product, now time.Time) (*contracts.ProductView, error) {
	effectivePrice, err := r.pricingCalculator.CalculateEffectivePrice(product.BasePrice(), product.Discount(), now)
	if err != nil {
		return nil, err
	}

	baseNumerator, err := product.BasePrice().NumeratorInt64()
	if err != nil {
		return nil, err
	}
	baseDenominator, err := product.BasePrice().DenominatorInt64()
	if err != nil {
		return nil, err
	}
	effectiveNumerator, err := effectivePrice.NumeratorInt64()
	if err != nil {
		return nil, err
	}
	effectiveDenominator, err := effectivePrice.DenominatorInt64()
	if err != nil {
		return nil, err
	}

	view := &contracts.ProductView{
		ProductID:                 product.ID(),
		Name:                      product.Name(),
		Description:               product.Description(),
		Category:                  product.Category(),
		Status:                    string(product.Status()),
		BasePriceNumerator:        baseNumerator,
		BasePriceDenominator:      baseDenominator,
		EffectivePriceNumerator:   effectiveNumerator,
		EffectivePriceDenominator: effectiveDenominator,
		CreatedAt:                 product.CreatedAt(),
		UpdatedAt:                 product.UpdatedAt(),
		ArchivedAt:                product.ArchivedAt(),
	}

	if discount := product.Discount(); discount != nil {
		view.DiscountPercent = discount.Percentage()
		if numerator, err := discount.PercentageNumeratorInt64(); err == nil {
			view.DiscountPercentNumerator = numerator
		}
		if denominator, err := discount.PercentageDenominatorInt64(); err == nil {
			view.DiscountPercentDenominator = denominator
		}
		start := discount.StartDate()
		end := discount.EndDate()
		view.DiscountStartDate = &start
		view.DiscountEndDate = &end
	}

	return view, nil
}

type OutboxRepo struct{}

func NewOutboxRepo() *OutboxRepo {
	return &OutboxRepo{}
}

func (r *OutboxRepo) InsertMut(event contracts.OutboxEvent) (*spanner.Mutation, error) {
	if event.EventID == "" {
		return nil, errors.New("outbox event id is required")
	}
	if event.EventType == "" {
		return nil, errors.New("outbox event type is required")
	}
	if event.AggregateID == "" {
		return nil, errors.New("outbox aggregate id is required")
	}

	data := &m_outbox.Data{
		EventID:     event.EventID,
		EventType:   event.EventType,
		AggregateID: event.AggregateID,
		Status:      event.Status,
		CreatedAt:   event.CreatedAt.UTC(),
	}

	var payload interface{}
	if err := json.Unmarshal([]byte(event.Payload), &payload); err != nil {
		return nil, fmt.Errorf("decode outbox payload: %w", err)
	}
	data.Payload = spanner.NullJSON{Value: payload, Valid: true}

	return m_outbox.InsertMut(data)
}

func toDomainProduct(data *m_product.Data) (*domain.Product, error) {
	basePrice, err := domain.NewMoney(data.BasePriceNumerator, data.BasePriceDenominator)
	if err != nil {
		return nil, err
	}

	var discount *domain.Discount
	if data.DiscountPercent.Valid {
		if data.DiscountStartDate == nil || data.DiscountEndDate == nil {
			return nil, domain.ErrInvalidDiscountPeriod
		}
		discount, err = domain.NewDiscount(&data.DiscountPercent.Numeric, *data.DiscountStartDate, *data.DiscountEndDate)
		if err != nil {
			return nil, err
		}
	}

	return domain.RehydrateProduct(
		data.ProductID,
		data.Name,
		data.Description,
		data.Category,
		basePrice,
		discount,
		domain.ProductStatus(data.Status),
		data.CreatedAt,
		data.UpdatedAt,
		data.ArchivedAt,
	)
}
