package e2e

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"strings"
	"testing"
	"time"

	"cloud.google.com/go/spanner"
	databaseadmin "cloud.google.com/go/spanner/admin/database/apiv1"
	instanceadmin "cloud.google.com/go/spanner/admin/instance/apiv1"
	databasepb "cloud.google.com/go/spanner/admin/database/apiv1/databasepb"
	instancepb "cloud.google.com/go/spanner/admin/instance/apiv1/instancepb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc"

	get_product_query "product-catalog-service/internal/app/product/queries/get_product"
	"product-catalog-service/internal/app/product/repo"
	archive_product_uc "product-catalog-service/internal/app/product/usecases/archive_product"
	activate_product_uc "product-catalog-service/internal/app/product/usecases/activate_product"
	apply_discount_uc "product-catalog-service/internal/app/product/usecases/apply_discount"
	create_product_uc "product-catalog-service/internal/app/product/usecases/create_product"
	update_product_uc "product-catalog-service/internal/app/product/usecases/update_product"
	"product-catalog-service/internal/app/product/domain"
	"product-catalog-service/internal/pkg/clock"
	"product-catalog-service/internal/pkg/committer"
)

const (
	testProjectID  = "local-project"
	testInstanceID = "product-catalog-instance"
)

type testEnvironment struct {
	client            *spanner.Client
	databaseName      string
	createProduct     *create_product_uc.Interactor
	updateProduct     *update_product_uc.Interactor
	activateProduct   *activate_product_uc.ActivateInteractor
	deactivateProduct *activate_product_uc.DeactivateInteractor
	archiveProduct    *archive_product_uc.Interactor
	applyDiscount     *apply_discount_uc.ApplyInteractor
	getProduct        *get_product_query.Query
}

func TestProductCreationFlow(t *testing.T) {
	env := setupTestEnvironment(t)
	ctx := context.Background()

	productID, err := env.createProduct.Execute(ctx, create_product_uc.Request{
		Name:                 "Test Product",
		Description:          "Test Description",
		Category:             "electronics",
		BasePriceNumerator:   1999,
		BasePriceDenominator: 100,
	})
	require.NoError(t, err)
	require.NotEmpty(t, productID)

	product, err := env.getProduct.Execute(ctx, productID)
	require.NoError(t, err)
	assert.Equal(t, "Test Product", product.Name)
	assert.Equal(t, "electronics", product.Category)

	events := getOutboxEvents(t, ctx, env.client, productID)
	require.Len(t, events, 1)
	assert.Equal(t, domain.EventTypeProductCreated, events[0].EventType)
}

func TestProductUpdateFlow(t *testing.T) {
	env := setupTestEnvironment(t)
	ctx := context.Background()

	productID, err := env.createProduct.Execute(ctx, create_product_uc.Request{
		Name:                 "Before Name",
		Description:          "Before Description",
		Category:             "books",
		BasePriceNumerator:   5000,
		BasePriceDenominator: 100,
	})
	require.NoError(t, err)

	err = env.updateProduct.Execute(ctx, update_product_uc.Request{
		ProductID:   productID,
		Name:        "After Name",
		Description: "After Description",
		Category:    "software",
	})
	require.NoError(t, err)

	product, err := env.getProduct.Execute(ctx, productID)
	require.NoError(t, err)
	assert.Equal(t, "After Name", product.Name)
	assert.Equal(t, "After Description", product.Description)
	assert.Equal(t, "software", product.Category)

	events := getOutboxEvents(t, ctx, env.client, productID)
	require.Len(t, events, 2)
	assert.Equal(t, domain.EventTypeProductCreated, events[0].EventType)
	assert.Equal(t, domain.EventTypeProductUpdated, events[1].EventType)
}

func TestDiscountApplicationFlow(t *testing.T) {
	env := setupTestEnvironment(t)
	ctx := context.Background()

	productID, err := env.createProduct.Execute(ctx, create_product_uc.Request{
		Name:                 "Discounted Product",
		Description:          "With discount",
		Category:             "electronics",
		BasePriceNumerator:   2000,
		BasePriceDenominator: 100,
	})
	require.NoError(t, err)

	err = env.activateProduct.Execute(ctx, activate_product_uc.Request{ProductID: productID})
	require.NoError(t, err)

	err = env.applyDiscount.Execute(ctx, apply_discount_uc.ApplyRequest{
		ProductID:          productID,
		PercentNumerator:   20,
		PercentDenominator: 100,
		StartDate:          time.Now().UTC().Add(-1 * time.Hour),
		EndDate:            time.Now().UTC().Add(1 * time.Hour),
	})
	require.NoError(t, err)

	product, err := env.getProduct.Execute(ctx, productID)
	require.NoError(t, err)

	effective := new(big.Rat).SetFrac64(product.EffectivePrice.Numerator, product.EffectivePrice.Denominator)
	expected := big.NewRat(16, 1)
	assert.Equal(t, 0, expected.Cmp(effective))

	events := getOutboxEvents(t, ctx, env.client, productID)
	require.Len(t, events, 3)
	assert.Equal(t, domain.EventTypeDiscountApplied, events[2].EventType)
}

func TestActivationDeactivationFlow(t *testing.T) {
	env := setupTestEnvironment(t)
	ctx := context.Background()

	productID, err := env.createProduct.Execute(ctx, create_product_uc.Request{
		Name:                 "State Product",
		Description:          "State flow",
		Category:             "tools",
		BasePriceNumerator:   1000,
		BasePriceDenominator: 100,
	})
	require.NoError(t, err)

	err = env.activateProduct.Execute(ctx, activate_product_uc.Request{ProductID: productID})
	require.NoError(t, err)

	err = env.deactivateProduct.Execute(ctx, activate_product_uc.Request{ProductID: productID})
	require.NoError(t, err)

	product, err := env.getProduct.Execute(ctx, productID)
	require.NoError(t, err)
	assert.Equal(t, string(domain.ProductStatusInactive), product.Status)

	events := getOutboxEvents(t, ctx, env.client, productID)
	require.Len(t, events, 3)
	assert.Equal(t, domain.EventTypeProductActivated, events[1].EventType)
	assert.Equal(t, domain.EventTypeProductDeactivated, events[2].EventType)
}

func TestBusinessRuleValidation(t *testing.T) {
	env := setupTestEnvironment(t)
	ctx := context.Background()

	productID, err := env.createProduct.Execute(ctx, create_product_uc.Request{
		Name:                 "Inactive Product",
		Description:          "Rules",
		Category:             "books",
		BasePriceNumerator:   1000,
		BasePriceDenominator: 100,
	})
	require.NoError(t, err)

	err = env.applyDiscount.Execute(ctx, apply_discount_uc.ApplyRequest{
		ProductID:          productID,
		PercentNumerator:   10,
		PercentDenominator: 100,
		StartDate:          time.Now().UTC().Add(-1 * time.Hour),
		EndDate:            time.Now().UTC().Add(1 * time.Hour),
	})
	assert.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrProductNotActive)
}

func TestArchiveProductFlow(t *testing.T) {
	env := setupTestEnvironment(t)
	ctx := context.Background()

	productID, err := env.createProduct.Execute(ctx, create_product_uc.Request{
		Name:                 "Archive Product",
		Description:          "Soft delete flow",
		Category:             "books",
		BasePriceNumerator:   1000,
		BasePriceDenominator: 100,
	})
	require.NoError(t, err)

	err = env.archiveProduct.Execute(ctx, archive_product_uc.Request{ProductID: productID})
	require.NoError(t, err)

	product, err := env.getProduct.Execute(ctx, productID)
	require.NoError(t, err)
	assert.Equal(t, string(domain.ProductStatusArchived), product.Status)
	assert.NotNil(t, product.ArchivedAt)

	err = env.updateProduct.Execute(ctx, update_product_uc.Request{
		ProductID:   productID,
		Name:        "Should Fail",
		Description: "Should Fail",
		Category:    "books",
	})
	assert.ErrorIs(t, err, domain.ErrProductArchived)
}

func TestConcurrentUpdatesFlow(t *testing.T) {
	env := setupTestEnvironment(t)
	ctx := context.Background()

	productID, err := env.createProduct.Execute(ctx, create_product_uc.Request{
		Name:                 "Concurrent Product",
		Description:          "Concurrent flow",
		Category:             "tools",
		BasePriceNumerator:   1000,
		BasePriceDenominator: 100,
	})
	require.NoError(t, err)

	updateRequests := []update_product_uc.Request{
		{
			ProductID:   productID,
			Name:        "Concurrent Name A",
			Description: "Concurrent Description A",
			Category:    "tools",
		},
		{
			ProductID:   productID,
			Name:        "Concurrent Name B",
			Description: "Concurrent Description B",
			Category:    "tools",
		},
	}

	var wg sync.WaitGroup
	errCh := make(chan error, len(updateRequests))
	for _, req := range updateRequests {
		request := req
		wg.Add(1)
		go func() {
			defer wg.Done()
			errCh <- env.updateProduct.Execute(ctx, request)
		}()
	}
	wg.Wait()
	close(errCh)

	for updateErr := range errCh {
		require.NoError(t, updateErr)
	}

	product, err := env.getProduct.Execute(ctx, productID)
	require.NoError(t, err)
	assert.Contains(t, []string{"Concurrent Name A", "Concurrent Name B"}, product.Name)

	events := getOutboxEvents(t, ctx, env.client, productID)
	assert.GreaterOrEqual(t, len(events), 2)
}

func setupTestEnvironment(t *testing.T) *testEnvironment {
	t.Helper()

	host := getenv("SPANNER_EMULATOR_HOST", "localhost:9010")
	require.NoError(t, os.Setenv("SPANNER_EMULATOR_HOST", host))

	clientOptions := emulatorClientOptions(host)
	ctx := context.Background()

	instanceClient, err := instanceadmin.NewInstanceAdminClient(ctx, clientOptions...)
	require.NoError(t, err)
	t.Cleanup(func() { _ = instanceClient.Close() })

	databaseClient, err := databaseadmin.NewDatabaseAdminClient(ctx, clientOptions...)
	require.NoError(t, err)
	t.Cleanup(func() { _ = databaseClient.Close() })

	require.NoError(t, ensureInstance(ctx, instanceClient))

	databaseID := fmt.Sprintf("pcat_%d", time.Now().UnixNano())
	databaseName := fmt.Sprintf("projects/%s/instances/%s/databases/%s", testProjectID, testInstanceID, databaseID)

	ddl := readMigrationDDL(t)
	operation, err := databaseClient.CreateDatabase(ctx, &databasepb.CreateDatabaseRequest{
		Parent:          fmt.Sprintf("projects/%s/instances/%s", testProjectID, testInstanceID),
		CreateStatement: fmt.Sprintf("CREATE DATABASE `%s`", databaseID),
		ExtraStatements: ddl,
	})
	require.NoError(t, err)
	_, err = operation.Wait(ctx)
	require.NoError(t, err)

	t.Cleanup(func() {
		dropErr := databaseClient.DropDatabase(context.Background(), &databasepb.DropDatabaseRequest{Database: databaseName})
		if dropErr != nil && status.Code(dropErr) != codes.NotFound {
			t.Logf("drop database: %v", dropErr)
		}
	})

	spannerClient, err := spanner.NewClient(ctx, databaseName, clientOptions...)
	require.NoError(t, err)
	t.Cleanup(func() { spannerClient.Close() })

	productRepo := repo.NewProductRepo(spannerClient)
	outboxRepo := repo.NewOutboxRepo()
	clockService := clock.NewSystemClock()
	spannerCommitter := committer.NewSpannerCommitter(spannerClient)

	return &testEnvironment{
		client:            spannerClient,
		databaseName:      databaseName,
		createProduct:     create_product_uc.NewInteractor(productRepo, outboxRepo, spannerCommitter, clockService),
		updateProduct:     update_product_uc.NewInteractor(productRepo, outboxRepo, spannerCommitter, clockService),
		activateProduct:   activate_product_uc.NewActivateInteractor(productRepo, outboxRepo, spannerCommitter, clockService),
		deactivateProduct: activate_product_uc.NewDeactivateInteractor(productRepo, outboxRepo, spannerCommitter, clockService),
		archiveProduct:    archive_product_uc.NewInteractor(productRepo, outboxRepo, spannerCommitter, clockService),
		applyDiscount:     apply_discount_uc.NewApplyInteractor(productRepo, outboxRepo, spannerCommitter, clockService),
		getProduct:        get_product_query.NewQuery(productRepo, clockService),
	}
}

func ensureInstance(ctx context.Context, client *instanceadmin.InstanceAdminClient) error {
	instanceName := fmt.Sprintf("projects/%s/instances/%s", testProjectID, testInstanceID)
	_, err := client.GetInstance(ctx, &instancepb.GetInstanceRequest{Name: instanceName})
	if err == nil {
		return nil
	}
	if status.Code(err) != codes.NotFound {
		return err
	}

	operation, err := client.CreateInstance(ctx, &instancepb.CreateInstanceRequest{
		Parent:     fmt.Sprintf("projects/%s", testProjectID),
		InstanceId: testInstanceID,
		Instance: &instancepb.Instance{
			Config:      fmt.Sprintf("projects/%s/instanceConfigs/emulator-config", testProjectID),
			DisplayName: "Product Catalog Test",
			NodeCount:   1,
		},
	})
	if err != nil {
		if status.Code(err) == codes.AlreadyExists {
			return nil
		}
		return err
	}

	_, err = operation.Wait(ctx)
	return err
}

func readMigrationDDL(t *testing.T) []string {
	t.Helper()

	_, currentFile, _, ok := runtime.Caller(0)
	require.True(t, ok)
	rootDir := filepath.Clean(filepath.Join(filepath.Dir(currentFile), "../.."))
	migrationPath := filepath.Join(rootDir, "migrations", "001_initial_schema.sql")

	content, err := os.ReadFile(migrationPath)
	require.NoError(t, err)

	rawStatements := strings.Split(string(content), ";")
	statements := make([]string, 0, len(rawStatements))
	for _, statement := range rawStatements {
		trimmed := strings.TrimSpace(statement)
		if trimmed == "" {
			continue
		}
		statements = append(statements, trimmed)
	}

	return statements
}

func emulatorClientOptions(host string) []option.ClientOption {
	if host == "" {
		return nil
	}

	return []option.ClientOption{
		option.WithEndpoint(host),
		option.WithoutAuthentication(),
		option.WithGRPCDialOption(grpc.WithTransportCredentials(insecure.NewCredentials())),
	}
}

type outboxEventRow struct {
	EventType string `spanner:"event_type"`
}

func getOutboxEvents(t *testing.T, ctx context.Context, client *spanner.Client, aggregateID string) []outboxEventRow {
	t.Helper()

	stmt := spanner.Statement{
		SQL: `
			SELECT event_type
			FROM outbox_events
			WHERE aggregate_id = @aggregate_id
			ORDER BY created_at ASC
		`,
		Params: map[string]interface{}{
			"aggregate_id": aggregateID,
		},
	}

	iter := client.Single().Query(ctx, stmt)
	defer iter.Stop()

	rows := make([]outboxEventRow, 0)
	for {
		row, err := iter.Next()
		if err != nil {
			if errors.Is(err, iterator.Done) {
				break
			}
			require.NoError(t, err)
		}

		var item outboxEventRow
		require.NoError(t, row.ToStruct(&item))
		rows = append(rows, item)
	}

	return rows
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
