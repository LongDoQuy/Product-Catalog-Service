package product

import (
	"errors"

	apply_discount "product-catalog-service/internal/app/product/usecases/apply_discount"
	create_product "product-catalog-service/internal/app/product/usecases/create_product"
	get_product "product-catalog-service/internal/app/product/queries/get_product"
	list_products "product-catalog-service/internal/app/product/queries/list_products"
	pb "product-catalog-service/proto/product/v1"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func mapToCreateProductRequest(req *pb.CreateProductRequest) (create_product.Request, error) {
	if req == nil || req.BasePrice == nil {
		return create_product.Request{}, errors.New("invalid create request")
	}

	return create_product.Request{
		Name:                 req.Name,
		Description:          req.Description,
		Category:             req.Category,
		BasePriceNumerator:   req.BasePrice.Numerator,
		BasePriceDenominator: req.BasePrice.Denominator,
	}, nil
}

func mapToApplyDiscountRequest(req *pb.ApplyDiscountRequest) (apply_discount.ApplyRequest, error) {
	if req == nil || req.Discount == nil || req.Discount.StartDate == nil || req.Discount.EndDate == nil {
		return apply_discount.ApplyRequest{}, errors.New("invalid discount request")
	}

	return apply_discount.ApplyRequest{
		ProductID:          req.ProductId,
		PercentNumerator:   req.Discount.PercentNumerator,
		PercentDenominator: req.Discount.PercentDenominator,
		StartDate:          req.Discount.StartDate.AsTime(),
		EndDate:            req.Discount.EndDate.AsTime(),
	}, nil
}

func mapToGetProductReply(dto *get_product.ProductDTO) *pb.GetProductReply {
	if dto == nil {
		return &pb.GetProductReply{}
	}

	product := &pb.Product{
		ProductId:   dto.ProductID,
		Name:        dto.Name,
		Description: dto.Description,
		Category:    dto.Category,
		Status:      dto.Status,
		BasePrice: &pb.Money{
			Numerator:   dto.BasePrice.Numerator,
			Denominator: dto.BasePrice.Denominator,
		},
		EffectivePrice: &pb.Money{
			Numerator:   dto.EffectivePrice.Numerator,
			Denominator: dto.EffectivePrice.Denominator,
		},
		CreatedAt: timestamppb.New(dto.CreatedAt),
		UpdatedAt: timestamppb.New(dto.UpdatedAt),
	}

	if dto.ArchivedAt != nil {
		product.ArchivedAt = timestamppb.New(*dto.ArchivedAt)
	}
	if dto.Discount != nil {
		product.Discount = &pb.Discount{
			PercentNumerator:   dto.Discount.PercentNumerator,
			PercentDenominator: dto.Discount.PercentDenominator,
			StartDate:          timestamppb.New(dto.Discount.StartDate),
			EndDate:            timestamppb.New(dto.Discount.EndDate),
		}
	}

	return &pb.GetProductReply{Product: product}
}

func mapToListProductsReply(dto *list_products.ListProductsDTO) *pb.ListProductsReply {
	if dto == nil {
		return &pb.ListProductsReply{}
	}

	result := &pb.ListProductsReply{
		Products:      make([]*pb.Product, 0, len(dto.Products)),
		NextPageToken: dto.NextPageToken,
	}

	for _, item := range dto.Products {
		product := &pb.Product{
			ProductId:   item.ProductID,
			Name:        item.Name,
			Description: item.Description,
			Category:    item.Category,
			Status:      item.Status,
			BasePrice: &pb.Money{
				Numerator:   item.BasePrice.Numerator,
				Denominator: item.BasePrice.Denominator,
			},
			EffectivePrice: &pb.Money{
				Numerator:   item.EffectivePrice.Numerator,
				Denominator: item.EffectivePrice.Denominator,
			},
			CreatedAt: timestamppb.New(item.CreatedAt),
			UpdatedAt: timestamppb.New(item.UpdatedAt),
		}
		if item.Discount != nil {
			product.Discount = &pb.Discount{
				PercentNumerator:   item.Discount.PercentNumerator,
				PercentDenominator: item.Discount.PercentDenominator,
				StartDate:          timestamppb.New(item.Discount.StartDate),
				EndDate:            timestamppb.New(item.Discount.EndDate),
			}
		}
		result.Products = append(result.Products, product)
	}

	return result
}
