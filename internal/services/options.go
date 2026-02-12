package services

import (
	"context"
	"fmt"

	"cloud.google.com/go/spanner"
	"google.golang.org/grpc"

	get_product_query "product-catalog-service/internal/app/product/queries/get_product"
	list_products_query "product-catalog-service/internal/app/product/queries/list_products"
	"product-catalog-service/internal/app/product/repo"
	archive_product_uc "product-catalog-service/internal/app/product/usecases/archive_product"
	activate_product_uc "product-catalog-service/internal/app/product/usecases/activate_product"
	apply_discount_uc "product-catalog-service/internal/app/product/usecases/apply_discount"
	create_product_uc "product-catalog-service/internal/app/product/usecases/create_product"
	update_product_uc "product-catalog-service/internal/app/product/usecases/update_product"
	"product-catalog-service/internal/pkg/clock"
	"product-catalog-service/internal/pkg/committer"
	grpcproduct "product-catalog-service/internal/transport/grpc/product"
	pb "product-catalog-service/proto/product/v1"
)

type Options struct {
	SpannerDatabase string
}

type App struct {
	spannerClient *spanner.Client
	grpcServer    *grpc.Server
}

func New(ctx context.Context, options Options) (*App, error) {
	if options.SpannerDatabase == "" {
		return nil, fmt.Errorf("spanner database is required")
	}

	spannerClient, err := spanner.NewClient(ctx, options.SpannerDatabase)
	if err != nil {
		return nil, fmt.Errorf("create spanner client: %w", err)
	}

	productRepo := repo.NewProductRepo(spannerClient)
	outboxRepo := repo.NewOutboxRepo()
	clockService := clock.NewSystemClock()
	spannerCommitter := committer.NewSpannerCommitter(spannerClient)

	createProduct := create_product_uc.NewInteractor(productRepo, outboxRepo, spannerCommitter, clockService)
	updateProduct := update_product_uc.NewInteractor(productRepo, outboxRepo, spannerCommitter, clockService)
	activateProduct := activate_product_uc.NewActivateInteractor(productRepo, outboxRepo, spannerCommitter, clockService)
	deactivateProduct := activate_product_uc.NewDeactivateInteractor(productRepo, outboxRepo, spannerCommitter, clockService)
	archiveProduct := archive_product_uc.NewInteractor(productRepo, outboxRepo, spannerCommitter, clockService)
	applyDiscount := apply_discount_uc.NewApplyInteractor(productRepo, outboxRepo, spannerCommitter, clockService)
	removeDiscount := apply_discount_uc.NewRemoveInteractor(productRepo, outboxRepo, spannerCommitter, clockService)

	getProduct := get_product_query.NewQuery(productRepo, clockService)
	listProducts := list_products_query.NewQuery(productRepo, clockService)

	handler := grpcproduct.NewHandler(
		grpcproduct.Commands{
			CreateProduct:     createProduct,
			UpdateProduct:     updateProduct,
			ActivateProduct:   activateProduct,
			DeactivateProduct: deactivateProduct,
			ArchiveProduct:    archiveProduct,
			ApplyDiscount:     applyDiscount,
			RemoveDiscount:    removeDiscount,
		},
		grpcproduct.Queries{
			GetProduct:   getProduct,
			ListProducts: listProducts,
		},
	)

	grpcServer := grpc.NewServer()
	pb.RegisterProductServiceServer(grpcServer, handler)

	return &App{
		spannerClient: spannerClient,
		grpcServer:    grpcServer,
	}, nil
}

func (a *App) GRPCServer() *grpc.Server {
	return a.grpcServer
}

func (a *App) Close() {
	if a.spannerClient != nil {
		a.spannerClient.Close()
	}
}
