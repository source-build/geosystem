package conver

import (
	"github.com/shopspring/decimal"
)

func FenToYuan(price uint64) float64 {
	d := decimal.New(1, 2)
	return decimal.NewFromInt(int64(price)).DivRound(d, 2).InexactFloat64()
}

func YuanToFen(price float64) float64 {
	d := decimal.New(1, 2)
	df := decimal.NewFromFloat(price).Mul(d).InexactFloat64()

	return df
}
