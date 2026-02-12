package domain

import "time"

const (
	EventTypeProductCreated     = "product.created"
	EventTypeProductUpdated     = "product.updated"
	EventTypeProductActivated   = "product.activated"
	EventTypeProductDeactivated = "product.deactivated"
	EventTypeDiscountApplied    = "product.discount.applied"
	EventTypeDiscountRemoved    = "product.discount.removed"
)

type DomainEvent interface {
	EventType() string
	AggregateID() string
	OccurredAt() time.Time
}

type ProductCreatedEvent struct {
	ProductID  string
	Name       string
	Category   string
	Status     string
	OccurredOn time.Time
}

func (e ProductCreatedEvent) EventType() string    { return EventTypeProductCreated }
func (e ProductCreatedEvent) AggregateID() string  { return e.ProductID }
func (e ProductCreatedEvent) OccurredAt() time.Time { return e.OccurredOn }

type ProductUpdatedEvent struct {
	ProductID  string
	OccurredOn time.Time
}

func (e ProductUpdatedEvent) EventType() string    { return EventTypeProductUpdated }
func (e ProductUpdatedEvent) AggregateID() string  { return e.ProductID }
func (e ProductUpdatedEvent) OccurredAt() time.Time { return e.OccurredOn }

type ProductActivatedEvent struct {
	ProductID  string
	OccurredOn time.Time
}

func (e ProductActivatedEvent) EventType() string    { return EventTypeProductActivated }
func (e ProductActivatedEvent) AggregateID() string  { return e.ProductID }
func (e ProductActivatedEvent) OccurredAt() time.Time { return e.OccurredOn }

type ProductDeactivatedEvent struct {
	ProductID  string
	OccurredOn time.Time
}

func (e ProductDeactivatedEvent) EventType() string    { return EventTypeProductDeactivated }
func (e ProductDeactivatedEvent) AggregateID() string  { return e.ProductID }
func (e ProductDeactivatedEvent) OccurredAt() time.Time { return e.OccurredOn }

type DiscountAppliedEvent struct {
	ProductID            string
	PercentNumerator     int64
	PercentDenominator   int64
	DiscountStartDate    time.Time
	DiscountEndDate      time.Time
	OccurredOn           time.Time
}

func (e DiscountAppliedEvent) EventType() string    { return EventTypeDiscountApplied }
func (e DiscountAppliedEvent) AggregateID() string  { return e.ProductID }
func (e DiscountAppliedEvent) OccurredAt() time.Time { return e.OccurredOn }

type DiscountRemovedEvent struct {
	ProductID  string
	OccurredOn time.Time
}

func (e DiscountRemovedEvent) EventType() string    { return EventTypeDiscountRemoved }
func (e DiscountRemovedEvent) AggregateID() string  { return e.ProductID }
func (e DiscountRemovedEvent) OccurredAt() time.Time { return e.OccurredOn }
