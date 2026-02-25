package domain

import "errors"

// Sentinel domain errors. Use errors.Is() for comparisons in upper layers.
var (
	ErrProductNotFound           = errors.New("product not found")
	ErrProductNotActive          = errors.New("product is not active")
	ErrProductAlreadyActive      = errors.New("product is already active")
	ErrProductAlreadyArchived    = errors.New("product is already archived")
	ErrProductAlreadyDeactivated = errors.New("product is already deactivated")
	ErrInvalidDiscountPeriod     = errors.New("discount end date must be after start date")
	ErrInvalidDiscountPercentage = errors.New("discount percentage must be between 0 and 100")
	ErrActiveDiscountExists      = errors.New("an active discount already exists for this product")
	ErrNoActiveDiscount          = errors.New("no active discount exists")
	ErrInvalidMoneyDenominator   = errors.New("money denominator cannot be zero")
	ErrNegativeAmount            = errors.New("amount cannot be negative")
	ErrEmptyProductName          = errors.New("product name cannot be empty")
	ErrEmptyCategory             = errors.New("product category cannot be empty")
)
