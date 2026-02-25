package product

import (
	"context"
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/forgecloudify/product-catalog-service/gen/product/v1"
)

// CreateProduct handles the CreateProduct RPC.
func (h *ProductHandler) CreateProduct(ctx context.Context, req *pb.CreateProductRequest) (*pb.CreateProductReply, error) {
	if err := validateCreateRequest(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	id, err := h.commands.CreateProduct.Execute(ctx, mapToCreateProductRequest(req))
	if err != nil {
		return nil, mapDomainError(err)
	}
	return &pb.CreateProductReply{ProductId: id}, nil
}

func validateCreateRequest(req *pb.CreateProductRequest) error {
	if req.Name == "" {
		return fmt.Errorf("name is required")
	}
	if req.Category == "" {
		return fmt.Errorf("category is required")
	}
	if req.BasePriceDenominator == 0 {
		return fmt.Errorf("base_price_denominator cannot be zero")
	}
	if req.BasePriceNumerator < 0 {
		return fmt.Errorf("base_price_numerator cannot be negative")
	}
	return nil
}
