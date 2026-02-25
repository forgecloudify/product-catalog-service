// Package update_product contains the use-case for updating product details.
package update_product

import (
	"context"

	"github.com/forgecloudify/product-catalog-service/internal/app/product/contracts"
	"github.com/forgecloudify/product-catalog-service/internal/pkg/clock"
	"github.com/forgecloudify/product-catalog-service/internal/pkg/commitplan"
	"github.com/forgecloudify/product-catalog-service/internal/pkg/committer"
	"github.com/forgecloudify/product-catalog-service/internal/pkg/outbox"
)

// Request carries the fields to update. Empty strings mean "no change".
type Request struct {
	ProductID   string
	Name        string
	Description string
	Category    string
}

// Interactor orchestrates the update-product use case.
type Interactor struct {
	repo      contracts.ProductRepository
	readModel contracts.ProductReadModel
	outbox    contracts.OutboxRepository
	committer committer.Committer
	clock     clock.Clock
}

// New creates an Interactor.
func New(
	repo contracts.ProductRepository,
	readModel contracts.ProductReadModel,
	ob contracts.OutboxRepository,
	c committer.Committer,
	clk clock.Clock,
) *Interactor {
	return &Interactor{repo: repo, readModel: readModel, outbox: ob, committer: c, clock: clk}
}

// Execute loads the product, applies the update, and commits atomically.
func (it *Interactor) Execute(ctx context.Context, req Request) error {
	product, err := it.readModel.GetDomainProduct(ctx, req.ProductID)
	if err != nil {
		return err
	}

	now := it.clock.Now()
	if err := product.Update(req.Name, req.Description, req.Category, now); err != nil {
		return err
	}

	plan := commitplan.NewPlan()
	plan.Add(it.repo.UpdateMut(product))

	for _, event := range product.DomainEvents() {
		plan.Add(it.outbox.InsertMut(outbox.BuildData(event, now)))
	}

	return it.committer.Apply(ctx, plan)
}
