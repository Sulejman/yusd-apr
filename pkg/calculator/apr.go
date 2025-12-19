package calculator

import (
	"fmt"
	"math"
	"math/big"
	"time"
)

type Snapshot struct {
	Date        time.Time `json:"date"`
	BlockNumber int64     `json:"block_number"`
	SharePrice  *big.Int  `json:"share_price"` // convertToAssets - not affected by deposits/withdrawals

	DailyAPR     *float64 `json:"daily_apr,omitempty"`     // 1-day APR (annualized)
	WeeklyAPR    *float64 `json:"weekly_apr,omitempty"`    // 7-day APR (annualized)
	DailyReturn  *float64 `json:"daily_return,omitempty"`  // Actual return over 1 day
	WeeklyReturn *float64 `json:"weekly_return,omitempty"` // Actual return over 7 days
}

type Calculator struct {
	decimals int
}

func NewCalculator(decimals int) *Calculator {
	return &Calculator{decimals: decimals}
}

func (c *Calculator) CalculateAPR(current, previous *Snapshot) (periodReturn, apr, days float64, err error) {
	if current.Date.Before(previous.Date) || current.Date.Equal(previous.Date) {
		return 0, 0, 0, fmt.Errorf("current must be after previous")
	}

	if current.SharePrice == nil || previous.SharePrice == nil {
		return 0, 0, 0, fmt.Errorf("share prices cannot be nil")
	}

	if current.SharePrice.Sign() <= 0 || previous.SharePrice.Sign() <= 0 {
		return 0, 0, 0, fmt.Errorf("share prices must be positive")
	}

	daysDiff := current.Date.Sub(previous.Date).Hours() / 24
	if daysDiff <= 0 {
		return 0, 0, 0, fmt.Errorf("time difference must be positive")
	}

	currentPrice := toFloat(current.SharePrice, c.decimals)
	previousPrice := toFloat(previous.SharePrice, c.decimals)

	if previousPrice == 0 {
		return 0, 0, 0, fmt.Errorf("previous price is zero")
	}

	priceChange := currentPrice - previousPrice
	returnFraction := priceChange / previousPrice
	periodReturn = returnFraction * 100
	apr = (returnFraction / daysDiff) * 365 * 100

	return periodReturn, apr, daysDiff, nil
}

func FindSnapshotByDate(snapshots []Snapshot, targetDate time.Time) *Snapshot {
	for i := range snapshots {
		if snapshots[i].Date.Equal(targetDate) {
			return &snapshots[i]
		}
	}
	return nil
}

func toFloat(val *big.Int, decimals int) float64 {
	fval := new(big.Float).SetInt(val)
	divisor := new(big.Float).SetFloat64(math.Pow10(decimals))
	result, _ := new(big.Float).Quo(fval, divisor).Float64()
	return result
}
