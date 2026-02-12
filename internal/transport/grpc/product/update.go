package product

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	archive_product "product-catalog-service/internal/app/product/usecases/archive_product"
	activate_product "product-catalog-service/internal/app/product/usecases/activate_product"
	apply_discount "product-catalog-service/internal/app/product/usecases/apply_discount"
	update_product "product-catalog-service/internal/app/product/usecases/update_product"
	pb "product-catalog-service/proto/product/v1"
)

func (h *Handler) UpdateProduct(ctx context.Context, req *pb.UpdateProductRequest) (*pb.UpdateProductReply, error) {
	if err := validateUpdateRequest(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	appReq := update_product.Request{
		ProductID:   req.ProductId,
		Name:        req.Name,
		Description: req.Description,
		Category:    req.Category,
	}

	if err := h.commands.UpdateProduct.Execute(ctx, appReq); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &pb.UpdateProductReply{Updated: true}, nil
}

func (h *Handler) ActivateProduct(ctx context.Context, req *pb.ActivateProductRequest) (*pb.ActivateProductReply, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	if err := validateProductID(req.ProductId); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err := h.commands.ActivateProduct.Execute(ctx, activate_product.Request{ProductID: req.ProductId}); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &pb.ActivateProductReply{Activated: true}, nil
}

func (h *Handler) DeactivateProduct(ctx context.Context, req *pb.DeactivateProductRequest) (*pb.DeactivateProductReply, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	if err := validateProductID(req.ProductId); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err := h.commands.DeactivateProduct.Execute(ctx, activate_product.Request{ProductID: req.ProductId}); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &pb.DeactivateProductReply{Deactivated: true}, nil
}

func (h *Handler) ArchiveProduct(ctx context.Context, req *pb.ArchiveProductRequest) (*pb.ArchiveProductReply, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	if err := validateProductID(req.ProductId); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err := h.commands.ArchiveProduct.Execute(ctx, archive_product.Request{ProductID: req.ProductId}); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &pb.ArchiveProductReply{Archived: true}, nil
}

func (h *Handler) ApplyDiscount(ctx context.Context, req *pb.ApplyDiscountRequest) (*pb.ApplyDiscountReply, error) {
	if err := validateApplyDiscountRequest(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	appReq, err := mapToApplyDiscountRequest(req)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err := h.commands.ApplyDiscount.Execute(ctx, appReq); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &pb.ApplyDiscountReply{Applied: true}, nil
}

func (h *Handler) RemoveDiscount(ctx context.Context, req *pb.RemoveDiscountRequest) (*pb.RemoveDiscountReply, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	if err := validateProductID(req.ProductId); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err := h.commands.RemoveDiscount.Execute(ctx, apply_discount.RemoveRequest{ProductID: req.ProductId}); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &pb.RemoveDiscountReply{Removed: true}, nil
}

func validateUpdateRequest(req *pb.UpdateProductRequest) error {
	if req == nil {
		return errors.New("request is required")
	}
	return validateProductID(req.ProductId)
}

func validateApplyDiscountRequest(req *pb.ApplyDiscountRequest) error {
	if req == nil {
		return errors.New("request is required")
	}
	if err := validateProductID(req.ProductId); err != nil {
		return err
	}
	if req.Discount == nil {
		return errors.New("discount is required")
	}
	if req.Discount.PercentDenominator == 0 {
		return errors.New("discount percent denominator cannot be zero")
	}
	if req.Discount.StartDate == nil || req.Discount.EndDate == nil {
		return errors.New("discount start_date and end_date are required")
	}
	return nil
}

func validateProductID(productID string) error {
	if productID == "" {
		return errors.New("product_id is required")
	}
	return nil
}
