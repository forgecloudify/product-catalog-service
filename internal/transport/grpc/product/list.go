package product

import (
	"context"

	pb "github.com/forgecloudify/product-catalog-service/gen/product/v1"
)

// ListProducts handles the ListProducts RPC.
func (h *ProductHandler) ListProducts(ctx context.Context, req *pb.ListProductsRequest) (*pb.ListProductsReply, error) {
	dto, err := h.queries.ListProducts.Execute(ctx, mapToListRequest(req))
	if err != nil {
		return nil, mapDomainError(err)
	}
	return mapProductListDTOToReply(dto), nil
}
