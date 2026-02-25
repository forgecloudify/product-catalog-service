package product

import (
	"math/big"

	pb "github.com/forgecloudify/product-catalog-service/gen/product/v1"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/queries/get_product"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/queries/list_products"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/usecases/apply_discount"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/usecases/create_product"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/usecases/update_product"
	timestamppb "google.golang.org/protobuf/types/known/timestamppb"
)

// --- Proto → Application request mappers ---

func mapToCreateProductRequest(req *pb.CreateProductRequest) create_product.Request {
	return create_product.Request{
		Name:                 req.Name,
		Description:          req.Description,
		Category:             req.Category,
		BasePriceNumerator:   req.BasePriceNumerator,
		BasePriceDenominator: req.BasePriceDenominator,
	}
}

func mapToUpdateProductRequest(req *pb.UpdateProductRequest) update_product.Request {
	return update_product.Request{
		ProductID:   req.ProductId,
		Name:        req.Name,
		Description: req.Description,
		Category:    req.Category,
	}
}

func mapToApplyDiscountRequest(req *pb.ApplyDiscountRequest) apply_discount.Request {
	pct := new(big.Rat)
	pct.SetString(req.Percentage) // silently defaults to 0 on invalid input; validation happens in domain
	return apply_discount.Request{
		ProductID:          req.ProductId,
		DiscountPercentage: pct,
		StartDate:          req.StartDate.AsTime(),
		EndDate:            req.EndDate.AsTime(),
	}
}

func mapToListRequest(req *pb.ListProductsRequest) list_products.ListRequest {
	return list_products.ListRequest{
		Category:  req.Category,
		PageSize:  req.PageSize,
		PageToken: req.PageToken,
	}
}

// --- Application DTO → Proto response mappers ---

func mapProductDTOToReply(dto *get_product.ProductDTO) *pb.GetProductReply {
	reply := &pb.GetProductReply{
		ProductId:      dto.ID,
		Name:           dto.Name,
		Description:    dto.Description,
		Category:       dto.Category,
		BasePrice:      dto.BasePrice,
		EffectivePrice: dto.EffectivePrice,
		Status:         dto.Status,
		CreatedAt:      timestamppb.New(dto.CreatedAt),
		UpdatedAt:      timestamppb.New(dto.UpdatedAt),
	}
	if dto.ArchivedAt != nil {
		reply.ArchivedAt = timestamppb.New(*dto.ArchivedAt)
	}
	return reply
}

func mapProductListDTOToReply(dto *list_products.ProductListDTO) *pb.ListProductsReply {
	summaries := make([]*pb.ProductSummary, 0, len(dto.Products))
	for _, p := range dto.Products {
		summaries = append(summaries, &pb.ProductSummary{
			ProductId:      p.ID,
			Name:           p.Name,
			Category:       p.Category,
			EffectivePrice: p.EffectivePrice,
			Status:         p.Status,
		})
	}
	return &pb.ListProductsReply{
		Products:      summaries,
		NextPageToken: dto.NextPageToken,
	}
}
