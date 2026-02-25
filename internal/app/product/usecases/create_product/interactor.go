// Package create_product contains the use-case for creating a new product.
package create_product

import (
	"context"

	"github.com/google/uuid"

	"github.com/forgecloudify/product-catalog-service/internal/app/product/contracts"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/domain"
	"github.com/forgecloudify/product-catalog-service/internal/pkg/clock"
	"github.com/forgecloudify/product-catalog-service/internal/pkg/commitplan"
	"github.com/forgecloudify/product-catalog-service/internal/pkg/committer"
	"github.com/forgecloudify/product-catalog-service/internal/pkg/outbox"
)

// Request carries the input data for creating a product.
type Request struct {
	Name                 string
	Description          string
	Category             string
	BasePriceNumerator   int64
	BasePriceDenominator int64
}

// Interactor orchestrates product creation following the Golden Mutation Pattern:
// create aggregate → build plan → apply plan atomically.
type Interactor struct {
	repo      contracts.ProductRepository
	outbox    contracts.OutboxRepository
	committer committer.Committer
	clock     clock.Clock
}

// New creates an Interactor with the given dependencies.
func New(
	repo contracts.ProductRepository,
	ob contracts.OutboxRepository,
	c committer.Committer,
	clk clock.Clock,
) *Interactor {
	return &Interactor{repo: repo, outbox: ob, committer: c, clock: clk}
}

// Execute creates a product and persists it together with its outbox events in
// a single atomic transaction. Returns the new product ID.
func (it *Interactor) Execute(ctx context.Context, req Request) (string, error) {
	basePrice, err := domain.NewMoney(req.BasePriceNumerator, req.BasePriceDenominator)
	if err != nil {
		return "", err
	}

	now := it.clock.Now()
	product, err := domain.NewProduct(uuid.New().String(), req.Name, req.Description, req.Category, basePrice, now)
	if err != nil {
		return "", err
	}

	plan := commitplan.NewPlan()
	plan.Add(it.repo.InsertMut(product))

	for _, event := range product.DomainEvents() {
		plan.Add(it.outbox.InsertMut(outbox.BuildData(event, now)))
	}

	if err := it.committer.Apply(ctx, plan); err != nil {
		return "", err
	}

	return product.ID(), nil
}
