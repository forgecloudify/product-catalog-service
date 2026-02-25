package domain

import (
	"math/big"
	"time"
)

// Discount is an immutable value object representing a percentage-based price
// reduction that is valid within a specific time window.
type Discount struct {
	percentage *big.Rat // 0–100
	startDate  time.Time
	endDate    time.Time
}

// NewDiscount creates a Discount value object.
//
// Rules:
//   - percentage must be in the range [0, 100]
//   - endDate must be strictly after startDate
func NewDiscount(percentage *big.Rat, startDate, endDate time.Time) (*Discount, error) {
	if percentage.Sign() < 0 || percentage.Cmp(big.NewRat(100, 1)) > 0 {
		return nil, ErrInvalidDiscountPercentage
	}
	if !endDate.After(startDate) {
		return nil, ErrInvalidDiscountPeriod
	}
	return &Discount{
		percentage: new(big.Rat).Set(percentage),
		startDate:  startDate,
		endDate:    endDate,
	}, nil
}

// Percentage returns a copy of the percentage rational to prevent mutation.
func (d *Discount) Percentage() *big.Rat { return new(big.Rat).Set(d.percentage) }

// StartDate returns the first moment the discount is valid (inclusive).
func (d *Discount) StartDate() time.Time { return d.startDate }

// EndDate returns the moment the discount expires (exclusive).
func (d *Discount) EndDate() time.Time { return d.endDate }

// IsValidAt reports whether the discount window covers time t.
// The window is [startDate, endDate).
func (d *Discount) IsValidAt(t time.Time) bool {
	return !t.Before(d.startDate) && t.Before(d.endDate)
}

// IsActiveAt is an alias for IsValidAt kept for expressive use at call sites.
func (d *Discount) IsActiveAt(t time.Time) bool {
	return d.IsValidAt(t)
}
