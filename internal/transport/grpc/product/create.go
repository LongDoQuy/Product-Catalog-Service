package product

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "product-catalog-service/proto/product/v1"
)

func (h *Handler) CreateProduct(ctx context.Context, req *pb.CreateProductRequest) (*pb.CreateProductReply, error) {
	if err := validateCreateRequest(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	appReq, err := mapToCreateProductRequest(req)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	productID, err := h.commands.CreateProduct.Execute(ctx, appReq)
	if err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &pb.CreateProductReply{ProductId: productID}, nil
}

func validateCreateRequest(req *pb.CreateProductRequest) error {
	if req == nil {
		return errors.New("request is required")
	}
	if req.BasePrice == nil {
		return errors.New("base_price is required")
	}
	if req.BasePrice.Denominator == 0 {
		return errors.New("base_price.denominator cannot be zero")
	}
	return nil
}
