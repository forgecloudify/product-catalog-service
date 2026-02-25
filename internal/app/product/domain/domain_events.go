package domain

import "time"

// DomainEvent is the base interface for all domain events captured by aggregates.
// Events are simple data structs — they carry intent, not behaviour.
type DomainEvent interface {
	EventType() string
	AggregateID() string
}

// ProductCreatedEvent is raised when a new Product is created.
type ProductCreatedEvent struct {
	ProductID  string
	Name       string
	Category   string
	OccurredAt time.Time
}

func (e *ProductCreatedEvent) EventType() string   { return "product.created" }
func (e *ProductCreatedEvent) AggregateID() string { return e.ProductID }

// ProductUpdatedEvent is raised when mutable product details change.
type ProductUpdatedEvent struct {
	ProductID  string
	OccurredAt time.Time
}

func (e *ProductUpdatedEvent) EventType() string   { return "product.updated" }
func (e *ProductUpdatedEvent) AggregateID() string { return e.ProductID }

// ProductActivatedEvent is raised when a product transitions to ACTIVE status.
type ProductActivatedEvent struct {
	ProductID  string
	OccurredAt time.Time
}

func (e *ProductActivatedEvent) EventType() string   { return "product.activated" }
func (e *ProductActivatedEvent) AggregateID() string { return e.ProductID }

// ProductDeactivatedEvent is raised when a product transitions to INACTIVE status.
type ProductDeactivatedEvent struct {
	ProductID  string
	OccurredAt time.Time
}

func (e *ProductDeactivatedEvent) EventType() string   { return "product.deactivated" }
func (e *ProductDeactivatedEvent) AggregateID() string { return e.ProductID }

// ProductArchivedEvent is raised when a product is soft-deleted.
type ProductArchivedEvent struct {
	ProductID  string
	OccurredAt time.Time
}

func (e *ProductArchivedEvent) EventType() string   { return "product.archived" }
func (e *ProductArchivedEvent) AggregateID() string { return e.ProductID }

// DiscountAppliedEvent is raised when a discount is attached to a product.
type DiscountAppliedEvent struct {
	ProductID  string
	OccurredAt time.Time
}

func (e *DiscountAppliedEvent) EventType() string   { return "product.discount_applied" }
func (e *DiscountAppliedEvent) AggregateID() string { return e.ProductID }

// DiscountRemovedEvent is raised when a discount is detached from a product.
type DiscountRemovedEvent struct {
	ProductID  string
	OccurredAt time.Time
}

func (e *DiscountRemovedEvent) EventType() string   { return "product.discount_removed" }
func (e *DiscountRemovedEvent) AggregateID() string { return e.ProductID }
