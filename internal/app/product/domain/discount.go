package domain

import (
	"math/big"
	"time"
)

type Discount struct {
	percentage *big.Rat
	startDate  time.Time
	endDate    time.Time
}

func NewDiscount(percentage *big.Rat, startDate, endDate time.Time) (*Discount, error) {
	if percentage == nil {
		return nil, ErrInvalidDiscountPercent
	}

	zero := new(big.Rat)
	one := big.NewRat(1, 1)
	if percentage.Cmp(zero) <= 0 || percentage.Cmp(one) > 0 {
		return nil, ErrInvalidDiscountPercent
	}

	if endDate.Before(startDate) {
		return nil, ErrInvalidDiscountPeriod
	}

	return &Discount{
		percentage: cloneRat(percentage),
		startDate:  startDate.UTC(),
		endDate:    endDate.UTC(),
	}, nil
}

func NewDiscountFromFraction(numerator, denominator int64, startDate, endDate time.Time) (*Discount, error) {
	if denominator == 0 {
		return nil, ErrInvalidDiscountPercent
	}
	return NewDiscount(new(big.Rat).SetFrac64(numerator, denominator), startDate, endDate)
}

func (d *Discount) Percentage() *big.Rat {
	if d == nil {
		return nil
	}
	return cloneRat(d.percentage)
}

func (d *Discount) PercentageNumeratorInt64() (int64, error) {
	if d == nil || d.percentage == nil {
		return 0, ErrInvalidDiscountPercent
	}
	if !d.percentage.Num().IsInt64() {
		return 0, ErrMoneyOutOfInt64Range
	}
	return d.percentage.Num().Int64(), nil
}

func (d *Discount) PercentageDenominatorInt64() (int64, error) {
	if d == nil || d.percentage == nil {
		return 0, ErrInvalidDiscountPercent
	}
	if !d.percentage.Denom().IsInt64() {
		return 0, ErrMoneyOutOfInt64Range
	}
	return d.percentage.Denom().Int64(), nil
}

func (d *Discount) StartDate() time.Time {
	if d == nil {
		return time.Time{}
	}
	return d.startDate
}

func (d *Discount) EndDate() time.Time {
	if d == nil {
		return time.Time{}
	}
	return d.endDate
}

func (d *Discount) IsValidAt(now time.Time) bool {
	if d == nil {
		return false
	}
	n := now.UTC()
	if n.Before(d.startDate) {
		return false
	}
	if n.After(d.endDate) {
		return false
	}
	return true
}
