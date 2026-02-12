package apply_discount

import (
	"context"
	"strings"
	"time"

	"product-catalog-service/internal/app/product/contracts"
	"product-catalog-service/internal/app/product/domain"
	"product-catalog-service/internal/app/product/usecases"
	"product-catalog-service/internal/pkg/clock"
	"product-catalog-service/internal/pkg/committer"
)

type ApplyRequest struct {
	ProductID            string
	PercentNumerator     int64
	PercentDenominator   int64
	StartDate            time.Time
	EndDate              time.Time
}

type RemoveRequest struct {
	ProductID string
}

type ApplyInteractor struct {
	repo      contracts.ProductRepository
	outbox    contracts.OutboxRepository
	committer committer.Committer
	clock     clock.Clock
	newID     func() string
}

func NewApplyInteractor(
	repo contracts.ProductRepository,
	outbox contracts.OutboxRepository,
	committer committer.Committer,
	clock clock.Clock,
) *ApplyInteractor {
	return &ApplyInteractor{
		repo:      repo,
		outbox:    outbox,
		committer: committer,
		clock:     clock,
		newID:     usecases.DefaultIDFactory,
	}
}

func (it *ApplyInteractor) Execute(ctx context.Context, req ApplyRequest) error {
	if strings.TrimSpace(req.ProductID) == "" {
		return domain.ErrInvalidProductID
	}

	product, err := it.repo.FindByID(ctx, req.ProductID)
	if err != nil {
		return err
	}

	discount, err := domain.NewDiscountFromFraction(
		req.PercentNumerator,
		req.PercentDenominator,
		req.StartDate,
		req.EndDate,
	)
	if err != nil {
		return err
	}

	now := it.clock.Now()
	if err := product.ApplyDiscount(discount, now); err != nil {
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

	return it.committer.Apply(ctx, plan)
}

type RemoveInteractor struct {
	repo      contracts.ProductRepository
	outbox    contracts.OutboxRepository
	committer committer.Committer
	clock     clock.Clock
	newID     func() string
}

func NewRemoveInteractor(
	repo contracts.ProductRepository,
	outbox contracts.OutboxRepository,
	committer committer.Committer,
	clock clock.Clock,
) *RemoveInteractor {
	return &RemoveInteractor{
		repo:      repo,
		outbox:    outbox,
		committer: committer,
		clock:     clock,
		newID:     usecases.DefaultIDFactory,
	}
}

func (it *RemoveInteractor) Execute(ctx context.Context, req RemoveRequest) error {
	if strings.TrimSpace(req.ProductID) == "" {
		return domain.ErrInvalidProductID
	}

	product, err := it.repo.FindByID(ctx, req.ProductID)
	if err != nil {
		return err
	}

	now := it.clock.Now()
	if err := product.RemoveDiscount(now); err != nil {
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

	return it.committer.Apply(ctx, plan)
}
