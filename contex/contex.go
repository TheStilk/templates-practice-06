package contex

import (
	"errors"

	"prac06/strategy"
)

type TraverBookingContex struct {
	strategy strategy.ICostCalculationStrategy
}

func (t *TraverBookingContex) SetCategory(s strategy.ICostCalculationStrategy) {
	t.strategy = s
}

func (t *TraverBookingContex) CalculateCost(req strategy.BookingRequest) (float64, error) {
	if t.strategy == nil {
		return 0, errors.New("strategy of calculating not set")
	}
	return t.strategy.CalculateCost(req)
}
