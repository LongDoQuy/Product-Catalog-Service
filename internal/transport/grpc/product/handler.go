package product

import (
	archive_product "product-catalog-service/internal/app/product/usecases/archive_product"
	activate_product "product-catalog-service/internal/app/product/usecases/activate_product"
	apply_discount "product-catalog-service/internal/app/product/usecases/apply_discount"
	create_product "product-catalog-service/internal/app/product/usecases/create_product"
	update_product "product-catalog-service/internal/app/product/usecases/update_product"
	get_product "product-catalog-service/internal/app/product/queries/get_product"
	list_products "product-catalog-service/internal/app/product/queries/list_products"
	pb "product-catalog-service/proto/product/v1"
)

type Commands struct {
	CreateProduct     *create_product.Interactor
	UpdateProduct     *update_product.Interactor
	ActivateProduct   *activate_product.ActivateInteractor
	DeactivateProduct *activate_product.DeactivateInteractor
	ArchiveProduct    *archive_product.Interactor
	ApplyDiscount     *apply_discount.ApplyInteractor
	RemoveDiscount    *apply_discount.RemoveInteractor
}

type Queries struct {
	GetProduct   *get_product.Query
	ListProducts *list_products.Query
}

type Handler struct {
	pb.UnimplementedProductServiceServer
	commands Commands
	queries  Queries
}

func NewHandler(commands Commands, queries Queries) *Handler {
	return &Handler{commands: commands, queries: queries}
}
