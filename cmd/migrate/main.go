package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	databaseadmin "cloud.google.com/go/spanner/admin/database/apiv1"
	instanceadmin "cloud.google.com/go/spanner/admin/instance/apiv1"
	databasepb "cloud.google.com/go/spanner/admin/database/apiv1/databasepb"
	instancepb "cloud.google.com/go/spanner/admin/instance/apiv1/instancepb"
	"google.golang.org/api/option"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	projectID := getenv("SPANNER_PROJECT_ID", "local-project")
	instanceID := getenv("SPANNER_INSTANCE", "product-catalog-instance")
	databaseID := getenv("SPANNER_DATABASE_ID", "product_catalog")
	migrationPath := getenv("MIGRATION_FILE", "migrations/001_initial_schema.sql")

	statements, err := loadDDLStatements(migrationPath)
	if err != nil {
		log.Fatalf("load ddl statements: %v", err)
	}

	clientOptions := buildClientOptions()

	instanceClient, err := instanceadmin.NewInstanceAdminClient(ctx, clientOptions...)
	if err != nil {
		log.Fatalf("create instance admin client: %v", err)
	}
	defer instanceClient.Close()

	databaseClient, err := databaseadmin.NewDatabaseAdminClient(ctx, clientOptions...)
	if err != nil {
		log.Fatalf("create database admin client: %v", err)
	}
	defer databaseClient.Close()

	if err := ensureInstance(ctx, instanceClient, projectID, instanceID); err != nil {
		log.Fatalf("ensure instance: %v", err)
	}

	if err := ensureDatabase(ctx, databaseClient, projectID, instanceID, databaseID, statements); err != nil {
		log.Fatalf("ensure database: %v", err)
	}

	log.Println("migration completed")
}

func ensureInstance(ctx context.Context, client *instanceadmin.InstanceAdminClient, projectID, instanceID string) error {
	instanceName := fmt.Sprintf("projects/%s/instances/%s", projectID, instanceID)
	_, err := client.GetInstance(ctx, &instancepb.GetInstanceRequest{Name: instanceName})
	if err == nil {
		return nil
	}
	if status.Code(err) != codes.NotFound {
		return err
	}

	operation, err := client.CreateInstance(ctx, &instancepb.CreateInstanceRequest{
		Parent:     fmt.Sprintf("projects/%s", projectID),
		InstanceId: instanceID,
		Instance: &instancepb.Instance{
			Config:      fmt.Sprintf("projects/%s/instanceConfigs/emulator-config", projectID),
			DisplayName: "Product Catalog",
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

func ensureDatabase(
	ctx context.Context,
	client *databaseadmin.DatabaseAdminClient,
	projectID string,
	instanceID string,
	databaseID string,
	statements []string,
) error {
	instanceName := fmt.Sprintf("projects/%s/instances/%s", projectID, instanceID)
	databaseName := fmt.Sprintf("%s/databases/%s", instanceName, databaseID)

	_, err := client.GetDatabase(ctx, &databasepb.GetDatabaseRequest{Name: databaseName})
	if err != nil && status.Code(err) != codes.NotFound {
		return err
	}

	if status.Code(err) == codes.NotFound {
		operation, createErr := client.CreateDatabase(ctx, &databasepb.CreateDatabaseRequest{
			Parent:          instanceName,
			CreateStatement: fmt.Sprintf("CREATE DATABASE `%s`", databaseID),
			ExtraStatements: statements,
		})
		if createErr != nil {
			if status.Code(createErr) == codes.AlreadyExists {
				return nil
			}
			return createErr
		}
		_, waitErr := operation.Wait(ctx)
		return waitErr
	}

	return nil
}

func loadDDLStatements(path string) ([]string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	raw := strings.Split(string(content), ";")
	statements := make([]string, 0, len(raw))
	for _, statement := range raw {
		trimmed := strings.TrimSpace(statement)
		if trimmed == "" {
			continue
		}
		statements = append(statements, trimmed)
	}

	return statements, nil
}

func buildClientOptions() []option.ClientOption {
	host := os.Getenv("SPANNER_EMULATOR_HOST")
	if host == "" {
		return nil
	}

	return []option.ClientOption{
		option.WithEndpoint(host),
		option.WithoutAuthentication(),
		option.WithGRPCDialOption(grpc.WithTransportCredentials(insecure.NewCredentials())),
	}
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
