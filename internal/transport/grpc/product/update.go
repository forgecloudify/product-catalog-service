package product

import (
	"context"
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/forgecloudify/product-catalog-service/gen/product/v1"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/usecases/activate_product"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/usecases/archive_product"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/usecases/deactivate_product"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/usecases/remove_discount"
)

// UpdateProduct handles the UpdateProduct RPC.
func (h *ProductHandler) UpdateProduct(ctx context.Context, req *pb.UpdateProductRequest) (*pb.UpdateProductReply, error) {
	if req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}
	if err := h.commands.UpdateProduct.Execute(ctx, mapToUpdateProductRequest(req)); err != nil {
		return nil, mapDomainError(err)
	}
	return &pb.UpdateProductReply{}, nil
}

// ActivateProduct handles the ActivateProduct RPC.
func (h *ProductHandler) ActivateProduct(ctx context.Context, req *pb.ActivateProductRequest) (*pb.ActivateProductReply, error) {
	if req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}
	if err := h.commands.ActivateProduct.Execute(ctx, activate_product.Request{ProductID: req.ProductId}); err != nil {
		return nil, mapDomainError(err)
	}
	return &pb.ActivateProductReply{}, nil
}

// DeactivateProduct handles the DeactivateProduct RPC.
func (h *ProductHandler) DeactivateProduct(ctx context.Context, req *pb.DeactivateProductRequest) (*pb.DeactivateProductReply, error) {
	if req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}
	if err := h.commands.DeactivateProduct.Execute(ctx, deactivate_product.Request{ProductID: req.ProductId}); err != nil {
		return nil, mapDomainError(err)
	}
	return &pb.DeactivateProductReply{}, nil
}

// ApplyDiscount handles the ApplyDiscount RPC.
func (h *ProductHandler) ApplyDiscount(ctx context.Context, req *pb.ApplyDiscountRequest) (*pb.ApplyDiscountReply, error) {
	if err := validateApplyDiscountRequest(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if err := h.commands.ApplyDiscount.Execute(ctx, mapToApplyDiscountRequest(req)); err != nil {
		return nil, mapDomainError(err)
	}
	return &pb.ApplyDiscountReply{}, nil
}

// RemoveDiscount handles the RemoveDiscount RPC.
func (h *ProductHandler) RemoveDiscount(ctx context.Context, req *pb.RemoveDiscountRequest) (*pb.RemoveDiscountReply, error) {
	if req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}
	if err := h.commands.RemoveDiscount.Execute(ctx, remove_discount.Request{ProductID: req.ProductId}); err != nil {
		return nil, mapDomainError(err)
	}
	return &pb.RemoveDiscountReply{}, nil
}

// ArchiveProduct handles the ArchiveProduct RPC.
func (h *ProductHandler) ArchiveProduct(ctx context.Context, req *pb.ArchiveProductRequest) (*pb.ArchiveProductReply, error) {
	if req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}
	if err := h.commands.ArchiveProduct.Execute(ctx, archive_product.Request{ProductID: req.ProductId}); err != nil {
		return nil, mapDomainError(err)
	}
	return &pb.ArchiveProductReply{}, nil
}

func validateApplyDiscountRequest(req *pb.ApplyDiscountRequest) error {
	if req.ProductId == "" {
		return fmt.Errorf("product_id is required")
	}
	if req.Percentage == "" {
		return fmt.Errorf("percentage is required")
	}
	if req.StartDate == nil {
		return fmt.Errorf("start_date is required")
	}
	if req.EndDate == nil {
		return fmt.Errorf("end_date is required")
	}
	return nil
}
