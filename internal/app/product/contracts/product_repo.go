package contracts

import (
	"context"
	"time"

	"cloud.google.com/go/spanner"
	"product-catalog-service/internal/app/product/domain"
)

type ProductRepository interface {
	FindByID(ctx context.Context, productID string) (*domain.Product, error)
	InsertMut(product *domain.Product) (*spanner.Mutation, error)
	UpdateMut(product *domain.Product) (*spanner.Mutation, error)
}

type OutboxEvent struct {
	EventID     string
	EventType   string
	AggregateID string
	Payload     string
	Status      string
	CreatedAt   time.Time
}

type OutboxRepository interface {
	InsertMut(event OutboxEvent) (*spanner.Mutation, error)
}
