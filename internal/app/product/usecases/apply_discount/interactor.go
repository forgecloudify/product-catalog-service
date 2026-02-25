// Package apply_discount contains the use-case for attaching a discount to an
// active product.
package apply_discount

import (
	"context"
	"math/big"
	"time"

	"github.com/forgecloudify/product-catalog-service/internal/app/product/contracts"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/domain"
	"github.com/forgecloudify/product-catalog-service/internal/pkg/clock"
	"github.com/forgecloudify/product-catalog-service/internal/pkg/commitplan"
	"github.com/forgecloudify/product-catalog-service/internal/pkg/committer"
	"github.com/forgecloudify/product-catalog-service/internal/pkg/outbox"
)

// Request carries the discount parameters. Percentage is expressed as a
// decimal string (e.g. "20.5" means 20.5%).
type Request struct {
	ProductID          string
	DiscountPercentage *big.Rat
	StartDate          time.Time
	EndDate            time.Time
}

// Interactor orchestrates the apply-discount use case.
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

// Execute loads the product, validates and applies the discount, and commits
// the changes atomically together with the outbox event.
func (it *Interactor) Execute(ctx context.Context, req Request) error {
	product, err := it.readModel.GetDomainProduct(ctx, req.ProductID)
	if err != nil {
		return err
	}

	discount, err := domain.NewDiscount(req.DiscountPercentage, req.StartDate, req.EndDate)
	if err != nil {
		return err
	}

	now := it.clock.Now()
	if err := product.ApplyDiscount(discount, now); err != nil {
		return err
	}

	plan := commitplan.NewPlan()
	plan.Add(it.repo.UpdateMut(product))

	for _, event := range product.DomainEvents() {
		plan.Add(it.outbox.InsertMut(outbox.BuildData(event, now)))
	}

	return it.committer.Apply(ctx, plan)
}
