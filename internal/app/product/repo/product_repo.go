// Package repo provides the Spanner-backed implementation of the product
// repository and read-model interfaces defined in contracts.
package repo

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"cloud.google.com/go/spanner"
	"google.golang.org/api/iterator"
	"google.golang.org/grpc/codes"

	"github.com/forgecloudify/product-catalog-service/internal/app/product/contracts"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/domain"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/domain/services"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/queries/get_product"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/queries/list_products"
	"github.com/forgecloudify/product-catalog-service/internal/models/m_outbox"
	"github.com/forgecloudify/product-catalog-service/internal/models/m_product"
	"github.com/forgecloudify/product-catalog-service/internal/pkg/clock"
)

// Compile-time interface checks.
var (
	_ contracts.ProductRepository = (*ProductRepo)(nil)
	_ contracts.ProductReadModel  = (*ProductRepo)(nil)
	_ contracts.OutboxRepository  = (*OutboxRepo)(nil)
)

// ProductRepo handles all product data access: write-side mutations and
// read-side projections.
type ProductRepo struct {
	client       *spanner.Client
	productModel *m_product.Model
	calculator   *services.PricingCalculator
	clock        clock.Clock
}

// New creates a ProductRepo.
func New(client *spanner.Client, clk clock.Clock) *ProductRepo {
	return &ProductRepo{
		client:       client,
		productModel: m_product.NewModel(),
		calculator:   services.New(),
		clock:        clk,
	}
}

// --- contracts.ProductRepository ---

// InsertMut returns a Spanner INSERT mutation for the product.
func (r *ProductRepo) InsertMut(p *domain.Product) *spanner.Mutation {
	return r.productModel.InsertMut(domainToData(p))
}

// UpdateMut returns a Spanner UPDATE mutation containing only the dirty fields
// tracked by the product's ChangeTracker. Returns nil when nothing changed.
func (r *ProductRepo) UpdateMut(p *domain.Product) *spanner.Mutation {
	if !p.Changes().HasChanges() {
		return nil
	}
	updates := make(map[string]interface{})

	if p.Changes().Dirty(domain.FieldName) {
		updates[m_product.Name] = p.Name()
	}
	if p.Changes().Dirty(domain.FieldDescription) {
		updates[m_product.Description] = p.Description()
	}
	if p.Changes().Dirty(domain.FieldCategory) {
		updates[m_product.Category] = p.Category()
	}
	if p.Changes().Dirty(domain.FieldStatus) {
		updates[m_product.Status] = string(p.Status())
	}
	if p.Changes().Dirty(domain.FieldDiscount) {
		if d := p.Discount(); d != nil {
			nullNum := spanner.NullNumeric{
				Numeric: *d.Percentage(),
				Valid:   true,
			}
			start := d.StartDate()
			end := d.EndDate()
			updates[m_product.DiscountPercent] = nullNum
			updates[m_product.DiscountStart] = &start
			updates[m_product.DiscountEnd] = &end
		} else {
			updates[m_product.DiscountPercent] = spanner.NullNumeric{}
			updates[m_product.DiscountStart] = (*time.Time)(nil)
			updates[m_product.DiscountEnd] = (*time.Time)(nil)
		}
	}
	if p.Changes().Dirty(domain.FieldArchivedAt) {
		updates[m_product.ArchivedAt] = p.ArchivedAt()
	}

	if len(updates) == 0 {
		return nil
	}
	updates[m_product.UpdatedAt] = p.UpdatedAt()
	return r.productModel.UpdateMut(p.ID(), updates)
}

// --- contracts.ProductReadModel ---

// GetByID reads a single product row and returns its DTO with the effective
// price pre-calculated.
func (r *ProductRepo) GetByID(ctx context.Context, id string) (*get_product.ProductDTO, error) {
	row, err := r.client.Single().ReadRow(ctx, m_product.Table,
		spanner.Key{id},
		[]string{
			m_product.ProductID, m_product.Name, m_product.Description, m_product.Category,
			m_product.BasePriceNum, m_product.BasePriceDenom,
			m_product.DiscountPercent, m_product.DiscountStart, m_product.DiscountEnd,
			m_product.Status, m_product.CreatedAt, m_product.UpdatedAt, m_product.ArchivedAt,
		},
	)
	if err != nil {
		if spanner.ErrCode(err) == codes.NotFound {
			return nil, domain.ErrProductNotFound
		}
		return nil, fmt.Errorf("repo: read product row: %w", err)
	}

	d, err := scanProductRow(row)
	if err != nil {
		return nil, err
	}
	p, err := dataToDomain(d)
	if err != nil {
		return nil, err
	}
	now := r.clock.Now()
	effectivePrice := r.calculator.EffectivePrice(p, now)

	return &get_product.ProductDTO{
		ID:             p.ID(),
		Name:           p.Name(),
		Description:    p.Description(),
		Category:       p.Category(),
		BasePrice:      p.BasePrice().String(),
		EffectivePrice: effectivePrice.FloatString(2),
		Status:         string(p.Status()),
		CreatedAt:      p.CreatedAt(),
		UpdatedAt:      p.UpdatedAt(),
		ArchivedAt:     p.ArchivedAt(),
	}, nil
}

// ListActive returns a paginated, optionally category-filtered list of ACTIVE
// products.
func (r *ProductRepo) ListActive(ctx context.Context, req list_products.ListRequest) (*list_products.ProductListDTO, error) {
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}

	var stmt spanner.Statement
	if req.Category != "" {
		stmt = spanner.NewStatement(
			`SELECT product_id, name, category,
			        base_price_numerator, base_price_denominator,
			        discount_percent, discount_start_date, discount_end_date, status
			 FROM products
			 WHERE status = 'ACTIVE' AND category = @category
			 ORDER BY name
			 LIMIT @limit`,
		)
		stmt.Params["category"] = req.Category
	} else {
		stmt = spanner.NewStatement(
			`SELECT product_id, name, category,
			        base_price_numerator, base_price_denominator,
			        discount_percent, discount_start_date, discount_end_date, status
			 FROM products
			 WHERE status = 'ACTIVE'
			 ORDER BY name
			 LIMIT @limit`,
		)
	}
	// Request one extra row to detect whether a next page exists.
	stmt.Params["limit"] = int64(pageSize + 1)

	iter := r.client.Single().Query(ctx, stmt)
	defer iter.Stop()

	var results []*list_products.ProductSummaryDTO
	now := r.clock.Now()

	for {
		row, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("repo: list products query: %w", err)
		}

		var (
			id, name, category, status  string
			basePriceNum, basePriceDenom int64
			discountPct                  spanner.NullNumeric
			discountStart, discountEnd   *time.Time
		)
		if err := row.Columns(
			&id, &name, &category,
			&basePriceNum, &basePriceDenom,
			&discountPct, &discountStart, &discountEnd,
			&status,
		); err != nil {
			return nil, fmt.Errorf("repo: scan product summary row: %w", err)
		}

		basePrice, err := domain.NewMoney(basePriceNum, basePriceDenom)
		if err != nil {
			return nil, fmt.Errorf("repo: reconstruct base price: %w", err)
		}

		var discount *domain.Discount
		if discountPct.Valid && discountStart != nil && discountEnd != nil {
			pct := new(big.Rat).Set(&discountPct.Numeric)
			discount, err = domain.NewDiscount(pct, *discountStart, *discountEnd)
			if err != nil {
				return nil, fmt.Errorf("repo: reconstruct discount: %w", err)
			}
		}

		p := domain.ReconstituteProduct(
			id, name, "", category,
			basePrice, discount,
			domain.ProductStatus(status),
			time.Time{}, time.Time{}, nil,
		)
		effectivePrice := r.calculator.EffectivePrice(p, now)

		results = append(results, &list_products.ProductSummaryDTO{
			ID:             id,
			Name:           name,
			Category:       category,
			EffectivePrice: effectivePrice.FloatString(2),
			Status:         status,
		})
	}

	dto := &list_products.ProductListDTO{Products: results}
	if int32(len(results)) > pageSize {
		dto.Products = results[:pageSize]
		// Use the last included item's ID as a simple opaque page token.
		dto.NextPageToken = results[pageSize-1].ID
	}
	return dto, nil
}

// GetDomainProduct loads the full domain aggregate needed by write-side
// interactors.
func (r *ProductRepo) GetDomainProduct(ctx context.Context, id string) (*domain.Product, error) {
	row, err := r.client.Single().ReadRow(ctx, m_product.Table,
		spanner.Key{id},
		[]string{
			m_product.ProductID, m_product.Name, m_product.Description, m_product.Category,
			m_product.BasePriceNum, m_product.BasePriceDenom,
			m_product.DiscountPercent, m_product.DiscountStart, m_product.DiscountEnd,
			m_product.Status, m_product.CreatedAt, m_product.UpdatedAt, m_product.ArchivedAt,
		},
	)
	if err != nil {
		if spanner.ErrCode(err) == codes.NotFound {
			return nil, domain.ErrProductNotFound
		}
		return nil, fmt.Errorf("repo: read product: %w", err)
	}
	d, err := scanProductRow(row)
	if err != nil {
		return nil, err
	}
	return dataToDomain(d)
}

// --- OutboxRepo ---

// OutboxRepo provides write-side mutations for the outbox_events table.
// It is deliberately separate from ProductRepo so neither type has a duplicate
// InsertMut method signature — Go does not allow method overloading.
type OutboxRepo struct {
	outboxModel *m_outbox.Model
}

// NewOutboxRepo creates an OutboxRepo.
func NewOutboxRepo() *OutboxRepo {
	return &OutboxRepo{outboxModel: m_outbox.NewModel()}
}

// InsertMut returns a Spanner INSERT mutation for the outbox event.
func (r *OutboxRepo) InsertMut(d *m_outbox.Data) *spanner.Mutation {
	return r.outboxModel.InsertMut(d)
}

// --- helpers ---

func domainToData(p *domain.Product) *m_product.Data {
	d := &m_product.Data{
		ProductID:      p.ID(),
		Name:           p.Name(),
		Description:    p.Description(),
		Category:       p.Category(),
		BasePriceNum:   p.BasePrice().Numerator(),
		BasePriceDenom: p.BasePrice().Denominator(),
		Status:         string(p.Status()),
		CreatedAt:      p.CreatedAt(),
		UpdatedAt:      p.UpdatedAt(),
		ArchivedAt:     p.ArchivedAt(),
	}
	if disc := p.Discount(); disc != nil {
		start := disc.StartDate()
		end := disc.EndDate()
		d.DiscountPercent = spanner.NullNumeric{
			Numeric: *disc.Percentage(),
			Valid:   true,
		}
		d.DiscountStart = &start
		d.DiscountEnd = &end
	}
	return d
}

func dataToDomain(d *m_product.Data) (*domain.Product, error) {
	basePrice, err := domain.NewMoney(d.BasePriceNum, d.BasePriceDenom)
	if err != nil {
		return nil, fmt.Errorf("repo: reconstitute base price: %w", err)
	}
	var discount *domain.Discount
	if d.DiscountPercent.Valid && d.DiscountStart != nil && d.DiscountEnd != nil {
		pct := new(big.Rat).Set(&d.DiscountPercent.Numeric)
		discount, err = domain.NewDiscount(pct, *d.DiscountStart, *d.DiscountEnd)
		if err != nil {
			return nil, fmt.Errorf("repo: reconstitute discount: %w", err)
		}
	}
	return domain.ReconstituteProduct(
		d.ProductID, d.Name, d.Description, d.Category,
		basePrice, discount, domain.ProductStatus(d.Status),
		d.CreatedAt, d.UpdatedAt, d.ArchivedAt,
	), nil
}

func scanProductRow(row *spanner.Row) (*m_product.Data, error) {
	d := &m_product.Data{}
	err := row.Columns(
		&d.ProductID, &d.Name, &d.Description, &d.Category,
		&d.BasePriceNum, &d.BasePriceDenom,
		&d.DiscountPercent, &d.DiscountStart, &d.DiscountEnd,
		&d.Status, &d.CreatedAt, &d.UpdatedAt, &d.ArchivedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("repo: scan product row: %w", err)
	}
	return d, nil
}
