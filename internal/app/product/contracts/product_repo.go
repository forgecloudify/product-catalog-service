// Package contracts defines the port interfaces that the application layer uses
// to communicate with the infrastructure layer. Concrete implementations live
// under internal/app/product/repo/.
package contracts

import (
	"cloud.google.com/go/spanner"

	"github.com/forgecloudify/product-catalog-service/internal/app/product/domain"
	"github.com/forgecloudify/product-catalog-service/internal/models/m_outbox"
)

// ProductRepository defines write-side mutations for the products table.
// Methods return *spanner.Mutation values; they never apply them. The caller
// (use-case interactor) is responsible for adding the mutation to a CommitPlan
// and applying the plan atomically.
type ProductRepository interface {
	// InsertMut returns a mutation that inserts the product row.
	InsertMut(p *domain.Product) *spanner.Mutation
	// UpdateMut returns a targeted update mutation built from the product's
	// ChangeTracker. Returns nil when there are no dirty fields.
	UpdateMut(p *domain.Product) *spanner.Mutation
}

// OutboxRepository defines write-side mutations for the outbox_events table.
type OutboxRepository interface {
	// InsertMut returns a mutation that inserts an outbox event row.
	InsertMut(d *m_outbox.Data) *spanner.Mutation
}
