package domain

import "math/big"

// Money is an immutable value object that represents a non-negative monetary
// amount stored as an exact rational number (numerator/denominator) to avoid
// floating-point rounding errors.
type Money struct {
	amount *big.Rat
}

// NewMoney constructs a Money value from a numerator and denominator.
// Returns ErrInvalidMoneyDenominator when denominator is 0 and
// ErrNegativeAmount when numerator is negative.
func NewMoney(numerator, denominator int64) (*Money, error) {
	if denominator == 0 {
		return nil, ErrInvalidMoneyDenominator
	}
	if numerator < 0 {
		return nil, ErrNegativeAmount
	}
	return &Money{amount: big.NewRat(numerator, denominator)}, nil
}

// Rat returns a copy of the underlying rational number so callers cannot
// mutate the internal state.
func (m *Money) Rat() *big.Rat { return new(big.Rat).Set(m.amount) }

// Numerator returns the numerator of the canonical (reduced) form.
func (m *Money) Numerator() int64 {
	return m.amount.Num().Int64()
}

// Denominator returns the denominator of the canonical (reduced) form.
func (m *Money) Denominator() int64 {
	return m.amount.Denom().Int64()
}

// Equal reports whether m and other represent the same rational value.
func (m *Money) Equal(other *Money) bool {
	return m.amount.Cmp(other.amount) == 0
}

// String returns the amount formatted as a decimal string with 2 decimal
// places (e.g. "19.99").
func (m *Money) String() string { return m.amount.FloatString(2) }
