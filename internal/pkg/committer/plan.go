// Package committer defines the Committer interface used by use-case interactors.
// Concrete implementations (e.g. the Spanner driver) live under
// internal/pkg/commitplan/drivers/.
package committer

import (
	"context"

	"github.com/forgecloudify/product-catalog-service/internal/pkg/commitplan"
)

// Committer applies a CommitPlan atomically to the underlying store.
// The interface is intentionally minimal; it hides all database details from
// the application layer.
type Committer interface {
	Apply(ctx context.Context, plan *commitplan.Plan) error
}
