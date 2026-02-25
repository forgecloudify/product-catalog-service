package list_products

import "context"

// productLister is the minimal read interface required by this query.
// Defined here (at the consumer) to avoid a circular import with contracts.
type productLister interface {
	ListActive(ctx context.Context, req ListRequest) (*ProductListDTO, error)
}

// Query is the CQRS read-side handler for listing products.
type Query struct {
	readModel productLister
}

// New creates a Query with the given read model implementation.
func New(readModel productLister) *Query {
	return &Query{readModel: readModel}
}

// Execute runs the list query and returns a paginated product list.
func (q *Query) Execute(ctx context.Context, req ListRequest) (*ProductListDTO, error) {
	return q.readModel.ListActive(ctx, req)
}
