package product

import (
	"errors"
	"strconv"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"product-catalog-service/internal/app/product/domain"
)

func mapDomainErrorToGRPC(err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidProductID),
		errors.Is(err, domain.ErrInvalidProductName),
		errors.Is(err, domain.ErrInvalidProductCategory),
		errors.Is(err, domain.ErrInvalidBasePrice),
		errors.Is(err, domain.ErrInvalidDiscountPercent),
		errors.Is(err, domain.ErrInvalidDiscountPeriod),
		errors.Is(err, domain.ErrInvalidMoneyDenominator):
		return status.Error(codes.InvalidArgument, err.Error())

	case errors.Is(err, domain.ErrProductNotFound):
		return status.Error(codes.NotFound, err.Error())

	case errors.Is(err, domain.ErrProductNotActive),
		errors.Is(err, domain.ErrProductAlreadyActive),
		errors.Is(err, domain.ErrProductAlreadyInactive),
		errors.Is(err, domain.ErrProductArchived),
		errors.Is(err, domain.ErrDiscountNotFound):
		return status.Error(codes.FailedPrecondition, err.Error())

	case errors.Is(err, domain.ErrActiveDiscountExists):
		return status.Error(codes.AlreadyExists, err.Error())
	}

	var numErr *strconv.NumError
	if errors.As(err, &numErr) {
		return status.Error(codes.InvalidArgument, err.Error())
	}

	return status.Error(codes.Internal, err.Error())
}
