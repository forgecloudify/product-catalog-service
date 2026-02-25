package list_products

// ListRequest carries pagination and filter parameters for the ListProducts query.
type ListRequest struct {
	Category  string
	PageSize  int32
	PageToken string
}

// ProductSummaryDTO is a lightweight product representation used in list
// responses. Heavy fields like description are omitted.
type ProductSummaryDTO struct {
	ID             string
	Name           string
	Category       string
	EffectivePrice string // decimal string
	Status         string
}

// ProductListDTO is the list query result.
type ProductListDTO struct {
	Products      []*ProductSummaryDTO
	NextPageToken string // empty when there are no more pages
}
