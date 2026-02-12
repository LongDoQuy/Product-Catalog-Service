package domain

import "errors"

var (
	ErrInvalidProductID         = errors.New("invalid product id")
	ErrInvalidProductName       = errors.New("invalid product name")
	ErrInvalidProductCategory   = errors.New("invalid product category")
	ErrInvalidBasePrice         = errors.New("invalid base price")
	ErrInvalidStatus            = errors.New("invalid product status")
	ErrProductNotActive         = errors.New("product is not active")
	ErrProductAlreadyActive     = errors.New("product is already active")
	ErrProductAlreadyInactive   = errors.New("product is already inactive")
	ErrProductArchived          = errors.New("product is archived")
	ErrProductNotFound          = errors.New("product not found")
	ErrInvalidDiscountPercent   = errors.New("invalid discount percent")
	ErrInvalidDiscountPeriod    = errors.New("invalid discount period")
	ErrActiveDiscountExists     = errors.New("active discount already exists")
	ErrDiscountNotFound         = errors.New("discount not found")
	ErrInvalidMoneyDenominator  = errors.New("invalid money denominator")
	ErrMoneyOutOfInt64Range     = errors.New("money value out of int64 range")
	ErrNegativeMoneyNotAllowed  = errors.New("negative money is not allowed")
)
