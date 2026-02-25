// Package e2e contains end-to-end tests that exercise the full application
// stack against a real Cloud Spanner emulator. The tests use the use-case
// interactors and query handlers directly — no gRPC calls are made.
//
// Prerequisites:
//   - Spanner emulator running on localhost:9010
//   - SPANNER_EMULATOR_HOST=localhost:9010
//   - The product-catalog database initialised with 001_initial_schema.sql
//
// Run:
//
//	SPANNER_EMULATOR_HOST=localhost:9010 go test ./tests/e2e/... -v -timeout 120s
package e2e

import (
	"context"
	"math/big"
	"os"
	"testing"
	"time"

	"cloud.google.com/go/spanner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/forgecloudify/product-catalog-service/internal/app/product/domain"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/usecases/activate_product"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/usecases/apply_discount"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/usecases/archive_product"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/usecases/create_product"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/usecases/deactivate_product"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/queries/list_products"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/usecases/remove_discount"
	"github.com/forgecloudify/product-catalog-service/internal/app/product/usecases/update_product"
	"github.com/forgecloudify/product-catalog-service/internal/services"
)

// setupTestDB connects to the Spanner emulator and returns a client and a
// cleanup function. It skips the test if SPANNER_EMULATOR_HOST is not set.
func setupTestDB(t *testing.T) (*spanner.Client, func()) {
	t.Helper()

	if os.Getenv("SPANNER_EMULATOR_HOST") == "" {
		t.Skip("SPANNER_EMULATOR_HOST not set — skipping e2e test")
	}

	ctx := context.Background()
	client, err := spanner.NewClient(ctx,
		"projects/test-project/instances/test-instance/databases/product-catalog",
	)
	require.NoError(t, err, "create spanner client")
	return client, func() { client.Close() }
}

// getOutboxEvents reads all outbox events for a given aggregate ID directly
// from Spanner so tests can assert that events were written correctly.
func getOutboxEvents(t *testing.T, client *spanner.Client, aggregateID string) []outboxRow {
	t.Helper()
	ctx := context.Background()

	stmt := spanner.NewStatement(
		`SELECT event_id, event_type, aggregate_id, status
		 FROM outbox_events
		 WHERE aggregate_id = @id
		 ORDER BY created_at`,
	)
	stmt.Params["id"] = aggregateID

	iter := client.Single().Query(ctx, stmt)
	defer iter.Stop()

	var rows []outboxRow
	for {
		row, err := iter.Next()
		if err != nil {
			break
		}
		var r outboxRow
		if err := row.Columns(&r.EventID, &r.EventType, &r.AggregateID, &r.Status); err != nil {
			t.Fatalf("scan outbox row: %v", err)
		}
		rows = append(rows, r)
	}
	return rows
}

type outboxRow struct {
	EventID     string
	EventType   string
	AggregateID string
	Status      string
}

// cleanupProduct deletes the product row so tests remain independent when the
// emulator database is reused between runs. Outbox rows are left in place;
// each test uses UUID-based product IDs so there is no interference.
// Deletion errors are non-fatal.
func cleanupProduct(t *testing.T, client *spanner.Client, productID string) {
	t.Helper()
	ctx := context.Background()
	_, err := client.Apply(ctx, []*spanner.Mutation{
		spanner.Delete("products", spanner.Key{productID}),
	})
	if err != nil {
		t.Logf("cleanup warning: %v", err)
	}
}

// TestProductCreationFlow creates a product and verifies the persisted state
// and the outbox event.
func TestProductCreationFlow(t *testing.T) {
	client, teardown := setupTestDB(t)
	defer teardown()

	container := services.NewContainer(client)
	ctx := context.Background()

	productID, err := container.Commands.CreateProduct.Execute(ctx, create_product.Request{
		Name:                 "Widget Pro",
		Description:          "The best widget",
		Category:             "widgets",
		BasePriceNumerator:   1999,
		BasePriceDenominator: 100,
	})
	require.NoError(t, err)
	assert.NotEmpty(t, productID)
	defer cleanupProduct(t, client, productID)

	// Verify the product can be queried.
	dto, err := container.Queries.GetProduct.Execute(ctx, productID)
	require.NoError(t, err)
	assert.Equal(t, "Widget Pro", dto.Name)
	assert.Equal(t, "The best widget", dto.Description)
	assert.Equal(t, "widgets", dto.Category)
	assert.Equal(t, "19.99", dto.BasePrice)
	assert.Equal(t, "19.99", dto.EffectivePrice) // no discount yet
	assert.Equal(t, string(domain.ProductStatusDraft), dto.Status)

	// Verify outbox event was created.
	events := getOutboxEvents(t, client, productID)
	require.Len(t, events, 1)
	assert.Equal(t, "product.created", events[0].EventType)
	assert.Equal(t, productID, events[0].AggregateID)
	assert.Equal(t, "PENDING", events[0].Status)
}

// TestProductUpdateFlow creates a product, updates it, and verifies the changes.
func TestProductUpdateFlow(t *testing.T) {
	client, teardown := setupTestDB(t)
	defer teardown()

	container := services.NewContainer(client)
	ctx := context.Background()

	productID, err := container.Commands.CreateProduct.Execute(ctx, create_product.Request{
		Name:                 "Old Name",
		Category:             "gadgets",
		BasePriceNumerator:   500,
		BasePriceDenominator: 100,
	})
	require.NoError(t, err)
	defer cleanupProduct(t, client, productID)

	err = container.Commands.UpdateProduct.Execute(ctx, update_product.Request{
		ProductID:   productID,
		Name:        "New Name",
		Description: "Updated description",
	})
	require.NoError(t, err)

	dto, err := container.Queries.GetProduct.Execute(ctx, productID)
	require.NoError(t, err)
	assert.Equal(t, "New Name", dto.Name)
	assert.Equal(t, "Updated description", dto.Description)
	assert.Equal(t, "gadgets", dto.Category) // unchanged

	events := getOutboxEvents(t, client, productID)
	require.Len(t, events, 2) // created + updated
	assert.Equal(t, "product.updated", events[1].EventType)
}

// TestDiscountApplicationFlow activates a product, applies a 20% discount, and
// verifies the effective price calculation.
func TestDiscountApplicationFlow(t *testing.T) {
	client, teardown := setupTestDB(t)
	defer teardown()

	container := services.NewContainer(client)
	ctx := context.Background()

	// Create and activate the product.
	productID, err := container.Commands.CreateProduct.Execute(ctx, create_product.Request{
		Name:                 "Discountable Item",
		Category:             "sale",
		BasePriceNumerator:   10000, // $100.00
		BasePriceDenominator: 100,
	})
	require.NoError(t, err)
	defer cleanupProduct(t, client, productID)

	err = container.Commands.ActivateProduct.Execute(ctx, activate_product.Request{ProductID: productID})
	require.NoError(t, err)

	// Apply 20% discount.
	now := time.Now().UTC()
	err = container.Commands.ApplyDiscount.Execute(ctx, apply_discount.Request{
		ProductID:          productID,
		DiscountPercentage: big.NewRat(20, 1), // 20%
		StartDate:          now.Add(-time.Hour),
		EndDate:            now.Add(24 * time.Hour),
	})
	require.NoError(t, err)

	// Effective price should be 100.00 - 20% = 80.00
	dto, err := container.Queries.GetProduct.Execute(ctx, productID)
	require.NoError(t, err)
	assert.Equal(t, "100.00", dto.BasePrice)
	assert.Equal(t, "80.00", dto.EffectivePrice)

	events := getOutboxEvents(t, client, productID)
	eventTypes := make([]string, len(events))
	for i, e := range events {
		eventTypes[i] = e.EventType
	}
	assert.Contains(t, eventTypes, "product.discount_applied")
}

// TestRemoveDiscountFlow applies a discount and then removes it, verifying the
// price reverts to the base price.
func TestRemoveDiscountFlow(t *testing.T) {
	client, teardown := setupTestDB(t)
	defer teardown()

	container := services.NewContainer(client)
	ctx := context.Background()

	productID, err := container.Commands.CreateProduct.Execute(ctx, create_product.Request{
		Name:                 "Remove Discount Test",
		Category:             "test",
		BasePriceNumerator:   5000,
		BasePriceDenominator: 100,
	})
	require.NoError(t, err)
	defer cleanupProduct(t, client, productID)

	require.NoError(t, container.Commands.ActivateProduct.Execute(ctx,
		activate_product.Request{ProductID: productID}))

	now := time.Now().UTC()
	require.NoError(t, container.Commands.ApplyDiscount.Execute(ctx, apply_discount.Request{
		ProductID:          productID,
		DiscountPercentage: big.NewRat(10, 1),
		StartDate:          now.Add(-time.Hour),
		EndDate:            now.Add(24 * time.Hour),
	}))

	require.NoError(t, container.Commands.RemoveDiscount.Execute(ctx,
		remove_discount.Request{ProductID: productID}))

	dto, err := container.Queries.GetProduct.Execute(ctx, productID)
	require.NoError(t, err)
	assert.Equal(t, dto.BasePrice, dto.EffectivePrice)

	events := getOutboxEvents(t, client, productID)
	eventTypes := make([]string, len(events))
	for i, e := range events {
		eventTypes[i] = e.EventType
	}
	assert.Contains(t, eventTypes, "product.discount_removed")
}

// TestActivationDeactivationFlow tests the product status lifecycle.
func TestActivationDeactivationFlow(t *testing.T) {
	client, teardown := setupTestDB(t)
	defer teardown()

	container := services.NewContainer(client)
	ctx := context.Background()

	productID, err := container.Commands.CreateProduct.Execute(ctx, create_product.Request{
		Name:                 "Status Test Product",
		Category:             "test",
		BasePriceNumerator:   100,
		BasePriceDenominator: 1,
	})
	require.NoError(t, err)
	defer cleanupProduct(t, client, productID)

	// Activate
	require.NoError(t, container.Commands.ActivateProduct.Execute(ctx,
		activate_product.Request{ProductID: productID}))

	dto, err := container.Queries.GetProduct.Execute(ctx, productID)
	require.NoError(t, err)
	assert.Equal(t, string(domain.ProductStatusActive), dto.Status)

	// Deactivate
	require.NoError(t, container.Commands.DeactivateProduct.Execute(ctx,
		deactivate_product.Request{ProductID: productID}))

	dto, err = container.Queries.GetProduct.Execute(ctx, productID)
	require.NoError(t, err)
	assert.Equal(t, string(domain.ProductStatusInactive), dto.Status)
}

// TestArchiveProductFlow tests that a product can be soft-deleted.
func TestArchiveProductFlow(t *testing.T) {
	client, teardown := setupTestDB(t)
	defer teardown()

	container := services.NewContainer(client)
	ctx := context.Background()

	productID, err := container.Commands.CreateProduct.Execute(ctx, create_product.Request{
		Name:                 "Archive Me",
		Category:             "test",
		BasePriceNumerator:   1,
		BasePriceDenominator: 1,
	})
	require.NoError(t, err)
	defer cleanupProduct(t, client, productID)

	require.NoError(t, container.Commands.ArchiveProduct.Execute(ctx,
		archive_product.Request{ProductID: productID}))

	dto, err := container.Queries.GetProduct.Execute(ctx, productID)
	require.NoError(t, err)
	assert.Equal(t, string(domain.ProductStatusArchived), dto.Status)
	assert.NotNil(t, dto.ArchivedAt)
}

// TestBusinessRuleValidation verifies that domain rules are enforced by
// use cases.
func TestBusinessRuleValidation(t *testing.T) {
	client, teardown := setupTestDB(t)
	defer teardown()

	container := services.NewContainer(client)
	ctx := context.Background()

	// Create a DRAFT product (not yet active).
	productID, err := container.Commands.CreateProduct.Execute(ctx, create_product.Request{
		Name:                 "Business Rule Test",
		Category:             "test",
		BasePriceNumerator:   100,
		BasePriceDenominator: 1,
	})
	require.NoError(t, err)
	defer cleanupProduct(t, client, productID)

	now := time.Now().UTC()

	t.Run("cannot apply discount to non-active product", func(t *testing.T) {
		err := container.Commands.ApplyDiscount.Execute(ctx, apply_discount.Request{
			ProductID:          productID,
			DiscountPercentage: big.NewRat(10, 1),
			StartDate:          now.Add(-time.Hour),
			EndDate:            now.Add(24 * time.Hour),
		})
		assert.ErrorIs(t, err, domain.ErrProductNotActive)
	})

	t.Run("cannot deactivate a draft product", func(t *testing.T) {
		err := container.Commands.DeactivateProduct.Execute(ctx,
			deactivate_product.Request{ProductID: productID})
		assert.ErrorIs(t, err, domain.ErrProductAlreadyDeactivated)
	})

	t.Run("cannot activate an already active product", func(t *testing.T) {
		require.NoError(t, container.Commands.ActivateProduct.Execute(ctx,
			activate_product.Request{ProductID: productID}))
		err := container.Commands.ActivateProduct.Execute(ctx,
			activate_product.Request{ProductID: productID})
		assert.ErrorIs(t, err, domain.ErrProductAlreadyActive)
	})

	t.Run("cannot operate on archived product", func(t *testing.T) {
		require.NoError(t, container.Commands.ArchiveProduct.Execute(ctx,
			archive_product.Request{ProductID: productID}))
		err := container.Commands.ActivateProduct.Execute(ctx,
			activate_product.Request{ProductID: productID})
		assert.ErrorIs(t, err, domain.ErrProductAlreadyArchived)
	})
}

// TestGetProductNotFound verifies the not-found error is surfaced correctly.
func TestGetProductNotFound(t *testing.T) {
	client, teardown := setupTestDB(t)
	defer teardown()

	container := services.NewContainer(client)
	ctx := context.Background()

	_, err := container.Queries.GetProduct.Execute(ctx, "non-existent-id")
	assert.ErrorIs(t, err, domain.ErrProductNotFound)
}

// TestListProductsFlow creates two active products and verifies the list query.
func TestListProductsFlow(t *testing.T) {
	client, teardown := setupTestDB(t)
	defer teardown()

	container := services.NewContainer(client)
	ctx := context.Background()

	ids := make([]string, 0, 2)
	for _, name := range []string{"Alpha Product", "Beta Product"} {
		id, err := container.Commands.CreateProduct.Execute(ctx, create_product.Request{
			Name:                 name,
			Category:             "e2e-list-test",
			BasePriceNumerator:   1000,
			BasePriceDenominator: 100,
		})
		require.NoError(t, err)
		ids = append(ids, id)
		require.NoError(t, container.Commands.ActivateProduct.Execute(ctx,
			activate_product.Request{ProductID: id}))
	}
	defer func() {
		for _, id := range ids {
			cleanupProduct(t, client, id)
		}
	}()

	result, err := container.Queries.ListProducts.Execute(ctx,
		list_products.ListRequest{
			Category: "e2e-list-test",
			PageSize: 10,
		},
	)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(result.Products), 2)
}
