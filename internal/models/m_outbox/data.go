package m_outbox

import (
	"sort"
	"time"

	"cloud.google.com/go/spanner"
)

type Data struct {
	EventID     string     `spanner:"event_id"`
	EventType   string     `spanner:"event_type"`
	AggregateID string     `spanner:"aggregate_id"`
	Payload     spanner.NullJSON `spanner:"payload"`
	Status      string     `spanner:"status"`
	CreatedAt   time.Time  `spanner:"created_at"`
	ProcessedAt *time.Time `spanner:"processed_at"`
}

func InsertMut(data *Data) (*spanner.Mutation, error) {
	if data == nil {
		return nil, nil
	}
	return spanner.InsertStruct(Table, data)
}

func UpdateMut(eventID string, updates map[string]interface{}) *spanner.Mutation {
	if len(updates) == 0 {
		return nil
	}

	columns := []string{EventID}
	values := []interface{}{eventID}

	keys := make([]string, 0, len(updates))
	for key := range updates {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	for _, key := range keys {
		columns = append(columns, key)
		values = append(values, updates[key])
	}

	return spanner.Update(Table, columns, values)
}
