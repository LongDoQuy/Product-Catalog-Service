package domain

import (
	"math/big"
)

type Money struct {
	amount *big.Rat
}

func NewMoney(numerator, denominator int64) (*Money, error) {
	if denominator <= 0 {
		return nil, ErrInvalidMoneyDenominator
	}

	value := new(big.Rat).SetFrac64(numerator, denominator)
	return NewMoneyFromRat(value)
}

func NewMoneyFromRat(value *big.Rat) (*Money, error) {
	if value == nil {
		return nil, ErrInvalidBasePrice
	}
	if value.Sign() < 0 {
		return nil, ErrNegativeMoneyNotAllowed
	}

	return &Money{amount: cloneRat(value)}, nil
}

func MustMoney(numerator, denominator int64) *Money {
	money, err := NewMoney(numerator, denominator)
	if err != nil {
		panic(err)
	}
	return money
}

func (m *Money) Amount() *big.Rat {
	if m == nil || m.amount == nil {
		return new(big.Rat)
	}
	return cloneRat(m.amount)
}

func (m *Money) NumeratorInt64() (int64, error) {
	if m == nil || m.amount == nil {
		return 0, ErrInvalidBasePrice
	}
	if !m.amount.Num().IsInt64() {
		return 0, ErrMoneyOutOfInt64Range
	}
	return m.amount.Num().Int64(), nil
}

func (m *Money) DenominatorInt64() (int64, error) {
	if m == nil || m.amount == nil {
		return 0, ErrInvalidBasePrice
	}
	if !m.amount.Denom().IsInt64() {
		return 0, ErrMoneyOutOfInt64Range
	}
	return m.amount.Denom().Int64(), nil
}

func (m *Money) Mul(multiplier *big.Rat) (*Money, error) {
	if m == nil || m.amount == nil {
		return nil, ErrInvalidBasePrice
	}
	if multiplier == nil {
		return nil, ErrInvalidDiscountPercent
	}

	result := new(big.Rat).Mul(m.amount, multiplier)
	return NewMoneyFromRat(result)
}

func (m *Money) Sub(other *Money) (*Money, error) {
	if m == nil || m.amount == nil {
		return nil, ErrInvalidBasePrice
	}
	if other == nil || other.amount == nil {
		return nil, ErrInvalidBasePrice
	}

	result := new(big.Rat).Sub(m.amount, other.amount)
	if result.Sign() < 0 {
		return nil, ErrNegativeMoneyNotAllowed
	}

	return NewMoneyFromRat(result)
}

func (m *Money) Equal(other *Money) bool {
	if m == nil || other == nil {
		return false
	}
	return m.amount.Cmp(other.amount) == 0
}

func (m *Money) RatString() string {
	if m == nil || m.amount == nil {
		return "0"
	}
	return m.amount.RatString()
}

func (m *Money) DecimalString(scale int) string {
	if m == nil || m.amount == nil {
		return "0"
	}
	if scale < 0 {
		scale = 0
	}
	return m.amount.FloatString(scale)
}

func cloneRat(value *big.Rat) *big.Rat {
	if value == nil {
		return nil
	}
	return new(big.Rat).Set(value)
}
