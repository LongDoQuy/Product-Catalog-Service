package update_product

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
	ProductID   string
	Name        string
	Description string
	Category    string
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

func (it *Interactor) Execute(ctx context.Context, req Request) error {
	if strings.TrimSpace(req.ProductID) == "" {
		return domain.ErrInvalidProductID
	}

	product, err := it.repo.FindByID(ctx, req.ProductID)
	if err != nil {
		return err
	}

	now := it.clock.Now()
	if err := product.UpdateDetails(req.Name, req.Description, req.Category, now); err != nil {
		return err
	}

	plan := committer.NewPlan()
	productMutation, err := it.repo.UpdateMut(product)
	if err != nil {
		return err
	}
	plan.Add(productMutation)

	if err := usecases.AddDomainEventsToPlan(plan, it.outbox, product.PullDomainEvents(), now, it.newID); err != nil {
		return err
	}

	if err := it.committer.Apply(ctx, plan); err != nil {
		return err
	}

	return nil
}
