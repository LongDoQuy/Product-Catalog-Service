package usecases

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"product-catalog-service/internal/app/product/contracts"
	"product-catalog-service/internal/app/product/domain"
	"product-catalog-service/internal/pkg/committer"
)

const OutboxStatusPending = "pending"

func DefaultIDFactory() string {
	return uuid.NewString()
}

func AddDomainEventsToPlan(
	plan *committer.Plan,
	outboxRepo contracts.OutboxRepository,
	events []domain.DomainEvent,
	now time.Time,
	newID func() string,
) error {
	if newID == nil {
		newID = DefaultIDFactory
	}

	for _, event := range events {
		payload, err := buildEventPayload(event)
		if err != nil {
			return err
		}

		record := contracts.OutboxEvent{
			EventID:     newID(),
			EventType:   event.EventType(),
			AggregateID: event.AggregateID(),
			Payload:     payload,
			Status:      OutboxStatusPending,
			CreatedAt:   now.UTC(),
		}

		mutation, err := outboxRepo.InsertMut(record)
		if err != nil {
			return err
		}
		plan.Add(mutation)
	}

	return nil
}

func buildEventPayload(event domain.DomainEvent) (string, error) {
	type eventEnvelope struct {
		Type       string      `json:"type"`
		Aggregate  string      `json:"aggregate_id"`
		OccurredAt time.Time   `json:"occurred_at"`
		Data       interface{} `json:"data"`
	}

	envelope := eventEnvelope{
		Type:       event.EventType(),
		Aggregate:  event.AggregateID(),
		OccurredAt: event.OccurredAt().UTC(),
		Data:       event,
	}

	encoded, err := json.Marshal(envelope)
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}
