// Package spannerdriver is the Cloud Spanner driver for commitplan.
// It translates a commitplan.Plan whose mutations are *spanner.Mutation values
// and applies them atomically via spanner.Client.Apply.
package spannerdriver

import (
	"context"
	"fmt"

	"cloud.google.com/go/spanner"

	"github.com/forgecloudify/product-catalog-service/internal/pkg/commitplan"
)

// Committer applies a CommitPlan against a Cloud Spanner database.
type Committer struct {
	client *spanner.Client
}

// New creates a Committer backed by the given Spanner client.
func New(client *spanner.Client) *Committer {
	return &Committer{client: client}
}

// Apply sends all mutations in the plan to Spanner as a single atomic write.
// It returns nil when the plan is empty (no-op). Each mutation in the plan
// must be of type *spanner.Mutation; any other type causes an error.
func (c *Committer) Apply(ctx context.Context, plan *commitplan.Plan) error {
	if plan.IsEmpty() {
		return nil
	}

	mutations := make([]*spanner.Mutation, 0, len(plan.Mutations()))
	for _, mut := range plan.Mutations() {
		m, ok := mut.(*spanner.Mutation)
		if !ok {
			return fmt.Errorf("spannerdriver: expected *spanner.Mutation, got %T", mut)
		}
		mutations = append(mutations, m)
	}

	_, err := c.client.Apply(ctx, mutations)
	return err
}
