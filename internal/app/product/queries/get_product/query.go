package get_product

import "context"

// productReader is the minimal read interface required by this query.
// Defined here (at the consumer) rather than importing contracts, which would
// create a circular dependency since contracts imports this package for the
// ProductDTO type.
type productReader interface {
	GetByID(ctx context.Context, id string) (*ProductDTO, error)
}

// Query is the CQRS read-side handler for fetching a single product by ID.
type Query struct {
	readModel productReader
}

// New creates a Query with the given read model implementation.
func New(readModel productReader) *Query {
	return &Query{readModel: readModel}
}

// Execute returns the product DTO for id, or an error if the product is not
// found or another failure occurs.
func (q *Query) Execute(ctx context.Context, id string) (*ProductDTO, error) {
	return q.readModel.GetByID(ctx, id)
}
