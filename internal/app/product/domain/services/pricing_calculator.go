// Package services contains domain services — stateless logic that operates
// across multiple value objects or aggregates but does not naturally belong on
// any single one.
package services

import (
	"math/big"
	"time"

	"github.com/forgecloudify/product-catalog-service/internal/app/product/domain"
)

// PricingCalculator calculates the effective (post-discount) price of a product.
// It is a pure domain service: no I/O, no infrastructure dependencies.
type PricingCalculator struct{}

// New returns a PricingCalculator.
func New() *PricingCalculator { return &PricingCalculator{} }

// EffectivePrice returns the price a customer would pay for the product at time
// now.  If no discount is active the base price is returned unchanged.
//
// Formula:  effectivePrice = basePrice - (basePrice × percentage / 100)
func (pc *PricingCalculator) EffectivePrice(product *domain.Product, now time.Time) *big.Rat {
	base := product.BasePrice().Rat()
	d := product.Discount()
	if d == nil || !d.IsActiveAt(now) {
		return base
	}
	// discountAmount = base * percentage / 100
	pct := d.Percentage()
	discountAmt := new(big.Rat).Mul(base, pct)
	discountAmt.Quo(discountAmt, big.NewRat(100, 1))
	return new(big.Rat).Sub(base, discountAmt)
}
