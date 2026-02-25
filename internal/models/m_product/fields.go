// Package m_product provides Spanner table/column name constants and mutation
// helpers for the products table.
package m_product

// Table and column name constants. Using constants prevents typos and makes
// schema refactors easy to find.
const (
	Table = "products"

	ProductID      = "product_id"
	Name           = "name"
	Description    = "description"
	Category       = "category"
	BasePriceNum   = "base_price_numerator"
	BasePriceDenom = "base_price_denominator"
	DiscountPercent = "discount_percent"
	DiscountStart  = "discount_start_date"
	DiscountEnd    = "discount_end_date"
	Status         = "status"
	CreatedAt      = "created_at"
	UpdatedAt      = "updated_at"
	ArchivedAt     = "archived_at"
)
