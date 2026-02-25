package product

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/forgecloudify/product-catalog-service/gen/product/v1"
)

// GetProduct handles the GetProduct RPC.
func (h *ProductHandler) GetProduct(ctx context.Context, req *pb.GetProductRequest) (*pb.GetProductReply, error) {
	if req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}

	dto, err := h.queries.GetProduct.Execute(ctx, req.ProductId)
	if err != nil {
		return nil, mapDomainError(err)
	}
	return mapProductDTOToReply(dto), nil
}
