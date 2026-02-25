// Package product provides the gRPC server handler for the ProductService.
// The handler is intentionally thin: it validates proto requests, delegates to
// use-case interactors / query handlers, and maps results back to proto replies.
package product

import (
	pb "github.com/forgecloudify/product-catalog-service/gen/product/v1"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/queries/get_product"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/queries/list_products"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/usecases/activate_product"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/usecases/apply_discount"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/usecases/archive_product"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/usecases/create_product"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/usecases/deactivate_product"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/usecases/remove_discount"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/usecases/update_product"
)

// Commands groups all write-side use-case interactors.
type Commands struct {
	CreateProduct    *create_product.Interactor
	UpdateProduct    *update_product.Interactor
	ApplyDiscount    *apply_discount.Interactor
	RemoveDiscount   *remove_discount.Interactor
	ActivateProduct  *activate_product.Interactor
	DeactivateProduct *deactivate_product.Interactor
	ArchiveProduct   *archive_product.Interactor
}

// Queries groups all read-side query handlers.
type Queries struct {
	GetProduct   *get_product.Query
	ListProducts *list_products.Query
}

// ProductHandler implements pb.ProductServiceServer.
type ProductHandler struct {
	pb.UnimplementedProductServiceServer
	commands Commands
	queries  Queries
}

// NewProductHandler creates a ProductHandler.
func NewProductHandler(commands Commands, queries Queries) *ProductHandler {
	return &ProductHandler{commands: commands, queries: queries}
}
