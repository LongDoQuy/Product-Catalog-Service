package domain

import (
	"strings"
	"time"
)

type ProductStatus string

const (
	ProductStatusInactive ProductStatus = "inactive"
	ProductStatusActive   ProductStatus = "active"
	ProductStatusArchived ProductStatus = "archived"
)

const (
	FieldName        = "name"
	FieldDescription = "description"
	FieldCategory    = "category"
	FieldStatus      = "status"
	FieldDiscount    = "discount"
	FieldArchivedAt  = "archived_at"
	FieldUpdatedAt   = "updated_at"
)

type Product struct {
	id          string
	name        string
	description string
	category    string
	basePrice   *Money
	discount    *Discount
	status      ProductStatus
	createdAt   time.Time
	updatedAt   time.Time
	archivedAt  *time.Time
	changes     *ChangeTracker
	events      []DomainEvent
}

func NewProduct(id, name, description, category string, basePrice *Money, now time.Time) (*Product, error) {
	if strings.TrimSpace(id) == "" {
		return nil, ErrInvalidProductID
	}
	if err := validateName(name); err != nil {
		return nil, err
	}
	if err := validateCategory(category); err != nil {
		return nil, err
	}
	if basePrice == nil {
		return nil, ErrInvalidBasePrice
	}

	timeNow := now.UTC()
	product := &Product{
		id:          id,
		name:        strings.TrimSpace(name),
		description: strings.TrimSpace(description),
		category:    strings.TrimSpace(category),
		basePrice:   basePrice,
		status:      ProductStatusInactive,
		createdAt:   timeNow,
		updatedAt:   timeNow,
		changes:     NewChangeTracker(),
		events:      make([]DomainEvent, 0, 8),
	}

	product.recordEvent(ProductCreatedEvent{
		ProductID:  product.id,
		Name:       product.name,
		Category:   product.category,
		Status:     string(product.status),
		OccurredOn: timeNow,
	})

	return product, nil
}

func RehydrateProduct(
	id string,
	name string,
	description string,
	category string,
	basePrice *Money,
	discount *Discount,
	status ProductStatus,
	createdAt time.Time,
	updatedAt time.Time,
	archivedAt *time.Time,
) (*Product, error) {
	if strings.TrimSpace(id) == "" {
		return nil, ErrInvalidProductID
	}
	if err := validateName(name); err != nil {
		return nil, err
	}
	if err := validateCategory(category); err != nil {
		return nil, err
	}
	if basePrice == nil {
		return nil, ErrInvalidBasePrice
	}
	if !isValidStatus(status) {
		return nil, ErrInvalidStatus
	}

	product := &Product{
		id:          id,
		name:        strings.TrimSpace(name),
		description: strings.TrimSpace(description),
		category:    strings.TrimSpace(category),
		basePrice:   basePrice,
		discount:    discount,
		status:      status,
		createdAt:   createdAt.UTC(),
		updatedAt:   updatedAt.UTC(),
		changes:     NewChangeTracker(),
		events:      make([]DomainEvent, 0, 8),
	}
	if archivedAt != nil {
		value := archivedAt.UTC()
		product.archivedAt = &value
	}

	return product, nil
}

func (p *Product) ID() string              { return p.id }
func (p *Product) Name() string            { return p.name }
func (p *Product) Description() string     { return p.description }
func (p *Product) Category() string        { return p.category }
func (p *Product) BasePrice() *Money       { return p.basePrice }
func (p *Product) Discount() *Discount     { return p.discount }
func (p *Product) Status() ProductStatus   { return p.status }
func (p *Product) CreatedAt() time.Time    { return p.createdAt }
func (p *Product) UpdatedAt() time.Time    { return p.updatedAt }
func (p *Product) Changes() *ChangeTracker { return p.changes }

func (p *Product) ArchivedAt() *time.Time {
	if p.archivedAt == nil {
		return nil
	}
	copyValue := p.archivedAt.UTC()
	return &copyValue
}

func (p *Product) DomainEvents() []DomainEvent {
	events := make([]DomainEvent, len(p.events))
	copy(events, p.events)
	return events
}

func (p *Product) PullDomainEvents() []DomainEvent {
	events := make([]DomainEvent, len(p.events))
	copy(events, p.events)
	p.events = p.events[:0]
	return events
}

func (p *Product) UpdateDetails(name, description, category string, now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductArchived
	}
	if err := validateName(name); err != nil {
		return err
	}
	if err := validateCategory(category); err != nil {
		return err
	}

	hasChanged := false
	trimmedName := strings.TrimSpace(name)
	trimmedDescription := strings.TrimSpace(description)
	trimmedCategory := strings.TrimSpace(category)

	if p.name != trimmedName {
		p.name = trimmedName
		p.changes.MarkDirty(FieldName)
		hasChanged = true
	}
	if p.description != trimmedDescription {
		p.description = trimmedDescription
		p.changes.MarkDirty(FieldDescription)
		hasChanged = true
	}
	if p.category != trimmedCategory {
		p.category = trimmedCategory
		p.changes.MarkDirty(FieldCategory)
		hasChanged = true
	}

	if !hasChanged {
		return nil
	}

	p.touch(now)
	p.recordEvent(ProductUpdatedEvent{
		ProductID:  p.id,
		OccurredOn: p.updatedAt,
	})

	return nil
}

func (p *Product) Activate(now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductArchived
	}
	if p.status == ProductStatusActive {
		return ErrProductAlreadyActive
	}

	p.status = ProductStatusActive
	p.changes.MarkDirty(FieldStatus)
	p.touch(now)
	p.recordEvent(ProductActivatedEvent{
		ProductID:  p.id,
		OccurredOn: p.updatedAt,
	})

	return nil
}

func (p *Product) Deactivate(now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductArchived
	}
	if p.status == ProductStatusInactive {
		return ErrProductAlreadyInactive
	}

	p.status = ProductStatusInactive
	p.changes.MarkDirty(FieldStatus)
	p.touch(now)
	p.recordEvent(ProductDeactivatedEvent{
		ProductID:  p.id,
		OccurredOn: p.updatedAt,
	})

	return nil
}

func (p *Product) Archive(now time.Time) error {
	if p.status == ProductStatusArchived {
		return nil
	}

	timeNow := now.UTC()
	p.status = ProductStatusArchived
	p.archivedAt = &timeNow
	p.changes.MarkDirty(FieldStatus)
	p.changes.MarkDirty(FieldArchivedAt)
	p.touch(timeNow)
	return nil
}

func (p *Product) ApplyDiscount(discount *Discount, now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductArchived
	}
	if p.status != ProductStatusActive {
		return ErrProductNotActive
	}
	if discount == nil {
		return ErrInvalidDiscountPercent
	}
	if !discount.IsValidAt(now) {
		return ErrInvalidDiscountPeriod
	}
	if p.discount != nil && p.discount.IsValidAt(now) {
		return ErrActiveDiscountExists
	}

	p.discount = discount
	p.changes.MarkDirty(FieldDiscount)
	p.touch(now)

	numerator, err := discount.PercentageNumeratorInt64()
	if err != nil {
		return err
	}
	denominator, err := discount.PercentageDenominatorInt64()
	if err != nil {
		return err
	}

	p.recordEvent(DiscountAppliedEvent{
		ProductID:          p.id,
		PercentNumerator:   numerator,
		PercentDenominator: denominator,
		DiscountStartDate:  discount.StartDate(),
		DiscountEndDate:    discount.EndDate(),
		OccurredOn:         p.updatedAt,
	})

	return nil
}

func (p *Product) RemoveDiscount(now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductArchived
	}
	if p.discount == nil {
		return ErrDiscountNotFound
	}

	p.discount = nil
	p.changes.MarkDirty(FieldDiscount)
	p.touch(now)
	p.recordEvent(DiscountRemovedEvent{
		ProductID:  p.id,
		OccurredOn: p.updatedAt,
	})
	return nil
}

func (p *Product) touch(now time.Time) {
	p.updatedAt = now.UTC()
	p.changes.MarkDirty(FieldUpdatedAt)
}

func (p *Product) recordEvent(event DomainEvent) {
	p.events = append(p.events, event)
}

func validateName(name string) error {
	if strings.TrimSpace(name) == "" {
		return ErrInvalidProductName
	}
	return nil
}

func validateCategory(category string) error {
	if strings.TrimSpace(category) == "" {
		return ErrInvalidProductCategory
	}
	return nil
}

func isValidStatus(status ProductStatus) bool {
	switch status {
	case ProductStatusActive, ProductStatusInactive, ProductStatusArchived:
		return true
	default:
		return false
	}
}

type ChangeTracker struct {
	dirtyFields map[string]struct{}
}

func NewChangeTracker() *ChangeTracker {
	return &ChangeTracker{dirtyFields: make(map[string]struct{})}
}

func (c *ChangeTracker) MarkDirty(field string) {
	if c == nil {
		return
	}
	c.dirtyFields[field] = struct{}{}
}

func (c *ChangeTracker) Dirty(field string) bool {
	if c == nil {
		return false
	}
	_, exists := c.dirtyFields[field]
	return exists
}

func (c *ChangeTracker) Reset() {
	if c == nil {
		return
	}
	c.dirtyFields = make(map[string]struct{})
}

func (c *ChangeTracker) DirtyFields() []string {
	if c == nil {
		return nil
	}
	fields := make([]string, 0, len(c.dirtyFields))
	for field := range c.dirtyFields {
		fields = append(fields, field)
	}
	return fields
}
