package product

import (
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/forgecloudify/product-catalog-service/internal/app/product/domain"
)

// mapDomainError translates a domain sentinel error into the appropriate gRPC
// status code. Unknown errors are mapped to codes.Internal to avoid leaking
// implementation details.
func mapDomainError(err error) error {
	switch {
	case errors.Is(err, domain.ErrProductNotFound):
		return status.Error(codes.NotFound, err.Error())

	case errors.Is(err, domain.ErrProductAlreadyActive),
		errors.Is(err, domain.ErrProductAlreadyArchived),
		errors.Is(err, domain.ErrProductAlreadyDeactivated),
		errors.Is(err, domain.ErrActiveDiscountExists),
		errors.Is(err, domain.ErrNoActiveDiscount):
		return status.Error(codes.FailedPrecondition, err.Error())

	case errors.Is(err, domain.ErrProductNotActive),
		errors.Is(err, domain.ErrInvalidDiscountPeriod),
		errors.Is(err, domain.ErrInvalidDiscountPercentage),
		errors.Is(err, domain.ErrInvalidMoneyDenominator),
		errors.Is(err, domain.ErrNegativeAmount),
		errors.Is(err, domain.ErrEmptyProductName),
		errors.Is(err, domain.ErrEmptyCategory):
		return status.Error(codes.InvalidArgument, err.Error())

	default:
		return status.Error(codes.Internal, "internal server error")
	}
}
