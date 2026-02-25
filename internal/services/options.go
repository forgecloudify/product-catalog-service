// Package services provides the dependency injection container for the
// application. It wires together infrastructure adapters, repository
// implementations, use-case interactors, and query handlers.
package services

import (
	"cloud.google.com/go/spanner"

	spannerdriver "github.com/forgecloudify/product-catalog-service/internal/pkg/commitplan/drivers/spanner"

	"github.com/forgecloudify/product-catalog-service/internal/app/product/queries/get_product"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/queries/list_products"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/repo"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/usecases/activate_product"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/usecases/apply_discount"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/usecases/archive_product"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/usecases/create_product"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/usecases/deactivate_product"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/usecases/remove_discount"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/usecases/update_product"
	grpchandler "github.com/forgecloudify/product-catalog-service/internal/transport/grpc/product"
	"github.com/forgecloudify/product-catalog-service/internal/pkg/clock"
)

// Container holds all application-level objects that need to be shared
// across the process lifetime.
type Container struct {
	Commands grpchandler.Commands
	Queries  grpchandler.Queries
}

// NewContainer wires the full dependency graph and returns a Container.
// It accepts a pre-constructed Spanner client so the caller controls the
// client lifecycle (including Close).
func NewContainer(spannerClient *spanner.Client) *Container {
	clk := clock.RealClock{}
	c := spannerdriver.New(spannerClient)

	productRepo := repo.New(spannerClient, clk)
	outboxRepo := repo.NewOutboxRepo()

	return &Container{
		Commands: grpchandler.Commands{
			CreateProduct: create_product.New(productRepo, outboxRepo, c, clk),
			UpdateProduct: update_product.New(productRepo, productRepo, outboxRepo, c, clk),
			ApplyDiscount: apply_discount.New(productRepo, productRepo, outboxRepo, c, clk),
			RemoveDiscount: remove_discount.New(productRepo, productRepo, outboxRepo, c, clk),
			ActivateProduct: activate_product.New(productRepo, productRepo, outboxRepo, c, clk),
			DeactivateProduct: deactivate_product.New(productRepo, productRepo, outboxRepo, c, clk),
			ArchiveProduct: archive_product.New(productRepo, productRepo, outboxRepo, c, clk),
		},
		Queries: grpchandler.Queries{
			GetProduct:   get_product.New(productRepo),
			ListProducts: list_products.New(productRepo),
		},
	}
}
