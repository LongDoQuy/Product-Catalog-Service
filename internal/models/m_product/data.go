package m_product

import (
	"sort"
	"time"

	"cloud.google.com/go/spanner"
)

type Data struct {
	ProductID            string    `spanner:"product_id"`
	Name                 string    `spanner:"name"`
	Description          string    `spanner:"description"`
	Category             string    `spanner:"category"`
	BasePriceNumerator   int64     `spanner:"base_price_numerator"`
	BasePriceDenominator int64     `spanner:"base_price_denominator"`
	DiscountPercent      spanner.NullNumeric `spanner:"discount_percent"`
	DiscountStartDate    *time.Time `spanner:"discount_start_date"`
	DiscountEndDate      *time.Time `spanner:"discount_end_date"`
	Status               string    `spanner:"status"`
	CreatedAt            time.Time `spanner:"created_at"`
	UpdatedAt            time.Time `spanner:"updated_at"`
	ArchivedAt           *time.Time `spanner:"archived_at"`
}

func InsertMut(data *Data) (*spanner.Mutation, error) {
	if data == nil {
		return nil, nil
	}
	return spanner.InsertStruct(Table, data)
}

func UpdateMut(productID string, updates map[string]interface{}) *spanner.Mutation {
	if len(updates) == 0 {
		return nil
	}

	columns := []string{ProductID}
	values := []interface{}{productID}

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
