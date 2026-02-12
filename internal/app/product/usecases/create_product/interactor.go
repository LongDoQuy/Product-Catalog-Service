package create_product

import (
	"context"
	"strings"

	"product-catalog-service/internal/app/product/contracts"
	"product-catalog-service/internal/app/product/domain"
	"product-catalog-service/internal/app/product/usecases"
	"product-catalog-service/internal/pkg/clock"
	"product-catalog-service/internal/pkg/committer"
)

type Request struct {
	Name                 string
	Description          string
	Category             string
	BasePriceNumerator   int64
	BasePriceDenominator int64
}

type Interactor struct {
	repo      contracts.ProductRepository
	outbox    contracts.OutboxRepository
	committer committer.Committer
	clock     clock.Clock
	newID     func() string
}

func NewInteractor(
	repo contracts.ProductRepository,
	outbox contracts.OutboxRepository,
	committer committer.Committer,
	clock clock.Clock,
) *Interactor {
	return &Interactor{
		repo:      repo,
		outbox:    outbox,
		committer: committer,
		clock:     clock,
		newID:     usecases.DefaultIDFactory,
	}
}

func (it *Interactor) Execute(ctx context.Context, req Request) (string, error) {
	if strings.TrimSpace(req.Name) == "" {
		return "", domain.ErrInvalidProductName
	}
	if strings.TrimSpace(req.Category) == "" {
		return "", domain.ErrInvalidProductCategory
	}

	now := it.clock.Now()
	basePrice, err := domain.NewMoney(req.BasePriceNumerator, req.BasePriceDenominator)
	if err != nil {
		return "", err
	}

	product, err := domain.NewProduct(
		it.newID(),
		req.Name,
		req.Description,
		req.Category,
		basePrice,
		now,
	)
	if err != nil {
		return "", err
	}

	plan := committer.NewPlan()

	productMutation, err := it.repo.InsertMut(product)
	if err != nil {
		return "", err
	}
	plan.Add(productMutation)

	if err := usecases.AddDomainEventsToPlan(plan, it.outbox, product.PullDomainEvents(), now, it.newID); err != nil {
		return "", err
	}

	if err := it.committer.Apply(ctx, plan); err != nil {
		return "", err
	}

	return product.ID(), nil
}
