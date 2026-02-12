package product

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "product-catalog-service/proto/product/v1"
)

func (h *Handler) GetProduct(ctx context.Context, req *pb.GetProductRequest) (*pb.GetProductReply, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	if err := validateProductID(req.ProductId); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	product, err := h.queries.GetProduct.Execute(ctx, req.ProductId)
	if err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return mapToGetProductReply(product), nil
}
