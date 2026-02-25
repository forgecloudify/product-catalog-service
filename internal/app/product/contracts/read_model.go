package contracts

import (
	"context"

	"github.com/forgecloudify/product-catalog-service/internal/app/product/domain"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/queries/get_product"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/queries/list_products"
)

// ProductReadModel provides read-only access to the product projection.
// Query handlers use this interface instead of going through the domain
// aggregate, which allows read paths to be optimised independently.
type ProductReadModel interface {
	// GetByID returns the DTO for a single product including its current
	// effective price.
	GetByID(ctx context.Context, id string) (*get_product.ProductDTO, error)

	// ListActive returns a paginated list of ACTIVE products, optionally
	// filtered by category.
	ListActive(ctx context.Context, req list_products.ListRequest) (*list_products.ProductListDTO, error)

	// GetDomainProduct loads the full domain aggregate for use by write-side
	// interactors that need to load-then-mutate.
	GetDomainProduct(ctx context.Context, id string) (*domain.Product, error)
}
