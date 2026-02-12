package product

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	list_products "product-catalog-service/internal/app/product/queries/list_products"
	pb "product-catalog-service/proto/product/v1"
)

func (h *Handler) ListProducts(ctx context.Context, req *pb.ListProductsRequest) (*pb.ListProductsReply, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	response, err := h.queries.ListProducts.Execute(ctx, list_products.Request{
		Category:  req.Category,
		PageSize:  req.PageSize,
		PageToken: req.PageToken,
	})
	if err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return mapToListProductsReply(response), nil
}
