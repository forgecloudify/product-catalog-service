package domain

import "time"

// ProductStatus is the lifecycle state of a product.
type ProductStatus string

const (
	ProductStatusDraft    ProductStatus = "DRAFT"
	ProductStatusActive   ProductStatus = "ACTIVE"
	ProductStatusInactive ProductStatus = "INACTIVE"
	ProductStatusArchived ProductStatus = "ARCHIVED"
)

// Field constants used by ChangeTracker and the repository update builder.
const (
	FieldName        = "name"
	FieldDescription = "description"
	FieldCategory    = "category"
	FieldStatus      = "status"
	FieldDiscount    = "discount"
	FieldArchivedAt  = "archived_at"
)

// ChangeTracker records which fields on an aggregate have been mutated since
// it was loaded or created. The repository uses this to build targeted UPDATE
// mutations instead of re-writing the entire row.
type ChangeTracker struct {
	dirtyFields map[string]bool
}

func newChangeTracker() *ChangeTracker {
	return &ChangeTracker{dirtyFields: make(map[string]bool)}
}

// MarkDirty registers field as having an uncommitted change.
func (ct *ChangeTracker) MarkDirty(field string) {
	ct.dirtyFields[field] = true
}

// Dirty reports whether field has been modified.
func (ct *ChangeTracker) Dirty(field string) bool {
	return ct.dirtyFields[field]
}

// HasChanges reports whether any field has been modified.
func (ct *ChangeTracker) HasChanges() bool {
	return len(ct.dirtyFields) > 0
}

// Product is the root aggregate for the product bounded context.
// All state changes go through exported methods that enforce business rules
// and capture domain events.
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

// NewProduct creates a new Product in DRAFT status and raises ProductCreatedEvent.
// id must be a pre-generated UUID supplied by the application layer.
func NewProduct(id, name, description, category string, basePrice *Money, now time.Time) (*Product, error) {
	if name == "" {
		return nil, ErrEmptyProductName
	}
	if category == "" {
		return nil, ErrEmptyCategory
	}
	p := &Product{
		id:          id,
		name:        name,
		description: description,
		category:    category,
		basePrice:   basePrice,
		status:      ProductStatusDraft,
		createdAt:   now,
		updatedAt:   now,
		changes:     newChangeTracker(),
	}
	p.events = append(p.events, &ProductCreatedEvent{
		ProductID:  p.id,
		Name:       p.name,
		Category:   p.category,
		OccurredAt: now,
	})
	return p, nil
}

// ReconstituteProduct rebuilds a Product from persistence data without raising
// any domain events. It is the only way to create a Product without a UUID
// or business-rule validation.
func ReconstituteProduct(
	id, name, description, category string,
	basePrice *Money,
	discount *Discount,
	status ProductStatus,
	createdAt, updatedAt time.Time,
	archivedAt *time.Time,
) *Product {
	return &Product{
		id:          id,
		name:        name,
		description: description,
		category:    category,
		basePrice:   basePrice,
		discount:    discount,
		status:      status,
		createdAt:   createdAt,
		updatedAt:   updatedAt,
		archivedAt:  archivedAt,
		changes:     newChangeTracker(),
	}
}

// --- Getters ---

func (p *Product) ID() string              { return p.id }
func (p *Product) Name() string            { return p.name }
func (p *Product) Description() string     { return p.description }
func (p *Product) Category() string        { return p.category }
func (p *Product) BasePrice() *Money       { return p.basePrice }
func (p *Product) Discount() *Discount     { return p.discount }
func (p *Product) Status() ProductStatus   { return p.status }
func (p *Product) CreatedAt() time.Time    { return p.createdAt }
func (p *Product) UpdatedAt() time.Time    { return p.updatedAt }
func (p *Product) ArchivedAt() *time.Time  { return p.archivedAt }
func (p *Product) Changes() *ChangeTracker { return p.changes }

// DomainEvents returns all events that were raised during this session.
func (p *Product) DomainEvents() []DomainEvent { return p.events }

// ClearEvents discards all accumulated domain events (e.g. after they have
// been persisted to the outbox).
func (p *Product) ClearEvents() { p.events = nil }

// --- Business methods ---

// Update changes mutable product details. It is a no-op for individual fields
// that carry the same value as the current state. Archived products cannot be
// updated.
func (p *Product) Update(name, description, category string, now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductAlreadyArchived
	}
	if name != "" && name != p.name {
		p.name = name
		p.changes.MarkDirty(FieldName)
	}
	if description != p.description {
		p.description = description
		p.changes.MarkDirty(FieldDescription)
	}
	if category != "" && category != p.category {
		p.category = category
		p.changes.MarkDirty(FieldCategory)
	}
	if p.changes.HasChanges() {
		p.updatedAt = now
		p.events = append(p.events, &ProductUpdatedEvent{ProductID: p.id, OccurredAt: now})
	}
	return nil
}

// Activate transitions the product to ACTIVE. Returns an error if the product
// is already active or archived.
func (p *Product) Activate(now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductAlreadyArchived
	}
	if p.status == ProductStatusActive {
		return ErrProductAlreadyActive
	}
	p.status = ProductStatusActive
	p.updatedAt = now
	p.changes.MarkDirty(FieldStatus)
	p.events = append(p.events, &ProductActivatedEvent{ProductID: p.id, OccurredAt: now})
	return nil
}

// Deactivate transitions the product to INACTIVE. Only ACTIVE products can be
// deactivated.
func (p *Product) Deactivate(now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductAlreadyArchived
	}
	if p.status != ProductStatusActive {
		return ErrProductAlreadyDeactivated
	}
	p.status = ProductStatusInactive
	p.updatedAt = now
	p.changes.MarkDirty(FieldStatus)
	p.events = append(p.events, &ProductDeactivatedEvent{ProductID: p.id, OccurredAt: now})
	return nil
}

// Archive permanently soft-deletes the product. Once archived a product cannot
// be modified.
func (p *Product) Archive(now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductAlreadyArchived
	}
	p.status = ProductStatusArchived
	p.archivedAt = &now
	p.updatedAt = now
	p.changes.MarkDirty(FieldStatus)
	p.changes.MarkDirty(FieldArchivedAt)
	p.events = append(p.events, &ProductArchivedEvent{ProductID: p.id, OccurredAt: now})
	return nil
}

// ApplyDiscount attaches a discount to the product. The product must be ACTIVE,
// the discount window must cover now, and there must be no currently active
// discount.
func (p *Product) ApplyDiscount(discount *Discount, now time.Time) error {
	if p.status != ProductStatusActive {
		return ErrProductNotActive
	}
	if !discount.IsValidAt(now) {
		return ErrInvalidDiscountPeriod
	}
	if p.discount != nil && p.discount.IsActiveAt(now) {
		return ErrActiveDiscountExists
	}
	p.discount = discount
	p.updatedAt = now
	p.changes.MarkDirty(FieldDiscount)
	p.events = append(p.events, &DiscountAppliedEvent{ProductID: p.id, OccurredAt: now})
	return nil
}

// RemoveDiscount detaches the current discount. Returns ErrNoActiveDiscount
// when there is no discount to remove.
func (p *Product) RemoveDiscount(now time.Time) error {
	if p.discount == nil {
		return ErrNoActiveDiscount
	}
	p.discount = nil
	p.updatedAt = now
	p.changes.MarkDirty(FieldDiscount)
	p.events = append(p.events, &DiscountRemovedEvent{ProductID: p.id, OccurredAt: now})
	return nil
}
