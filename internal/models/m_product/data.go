package m_product

import (
	"time"

	"cloud.google.com/go/spanner"
)

// Data is a plain struct that mirrors a row in the products Spanner table.
// DiscountPercent uses spanner.NullNumeric to faithfully represent the
// nullable NUMERIC column — the Spanner Go client cannot scan NUMERIC into
// a *string directly.
type Data struct {
	ProductID      string
	Name           string
	Description    string
	Category       string
	BasePriceNum   int64
	BasePriceDenom int64
	// DiscountPercent is valid only when a discount is set.
	DiscountPercent spanner.NullNumeric
	DiscountStart   *time.Time
	DiscountEnd     *time.Time
	Status          string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	ArchivedAt      *time.Time
}

// Model provides Spanner mutation factory methods for the products table.
type Model struct{}

// NewModel returns a Model.
func NewModel() *Model { return &Model{} }

// InsertMut returns a Spanner INSERT mutation for d.
func (m *Model) InsertMut(d *Data) *spanner.Mutation {
	return spanner.InsertMap(Table, map[string]interface{}{
		ProductID:       d.ProductID,
		Name:            d.Name,
		Description:     d.Description,
		Category:        d.Category,
		BasePriceNum:    d.BasePriceNum,
		BasePriceDenom:  d.BasePriceDenom,
		DiscountPercent: d.DiscountPercent, // spanner.NullNumeric handles nil/null correctly
		DiscountStart:   d.DiscountStart,
		DiscountEnd:     d.DiscountEnd,
		Status:          d.Status,
		CreatedAt:       d.CreatedAt,
		UpdatedAt:       d.UpdatedAt,
		ArchivedAt:      d.ArchivedAt,
	})
}

// UpdateMut returns a Spanner UPDATE mutation for the row identified by id.
func (m *Model) UpdateMut(id string, fields map[string]interface{}) *spanner.Mutation {
	fields[ProductID] = id
	return spanner.UpdateMap(Table, fields)
}
