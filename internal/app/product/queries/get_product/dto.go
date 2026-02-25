package get_product

import "time"

// ProductDTO is the read-side representation of a product returned by the
// GetProduct query. It carries pre-formatted price strings so the transport
// layer does not need to perform any calculations.
type ProductDTO struct {
	ID             string
	Name           string
	Description    string
	Category       string
	BasePrice      string // decimal string, e.g. "19.99"
	EffectivePrice string // decimal string after applying any active discount
	Status         string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	ArchivedAt     *time.Time
}
