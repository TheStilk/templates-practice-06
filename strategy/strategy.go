package strategy

import (
	"errors"
)

type BookingRequest struct {
	Distance     float64
	Passagers    int
	HasLuggage   bool
	IsChild      bool
	IsSenior     bool
	ServiceClass string
}

type ICostCalculationStrategy interface {
	CalculateCost(req BookingRequest) (float64, error)
}

type (
	AirplaneStrategy struct{}
	TrainStrategy    struct{}
	CarStrategy      struct{}
	BusStrategy      struct{}
)

func (a AirplaneStrategy) CalculateCost(req BookingRequest) (float64, error) {
	if req.Distance <= 0 || req.Passagers <= 0 {
		return 0, errors.New("uncorrect data: passagers and distance must be positive")
	}

	base := req.Distance * 500
	if req.ServiceClass == "bisiness" {
		base *= 2
	}
	if req.HasLuggage {
		base += float64(req.Passagers) * 20
	}
	total := base * float64(req.Passagers)
	if req.IsChild {
		total *= 0.7
	} else if req.IsSenior {
		total *= 0.9
	}
	return total, nil
}

func (t TrainStrategy) CalculateCost(req BookingRequest) (float64, error) {
	if req.Distance <= 0 || req.Passagers <= 0 {
		return 0, errors.New("uncorrect data: passagers and distance must be positive")
	}

	base := req.Distance * 50
	if req.ServiceClass == "bisiness" {
		base *= 2
	}
	if req.HasLuggage {
		base += float64(req.Passagers) * 5
	}
	total := base * float64(req.Passagers)
	if req.IsChild {
		total *= 0.6
	} else if req.IsSenior {
		total *= 0.8
	}
	return total, nil
}

func (c CarStrategy) CalculateCost(req BookingRequest) (float64, error) {
	if req.Distance <= 0 || req.Passagers <= 0 {
		return 0, errors.New("uncorrect data: passagers and distance must be positive")
	}

	base := req.Distance * 40
	if req.ServiceClass == "bisiness" {
		base *= 1.5
	}
	if req.HasLuggage {
		base += float64(req.Passagers) * 3
	}
	total := base * float64(req.Passagers)
	// every one equal B)
	return total, nil
}

func (b BusStrategy) CalculateCost(req BookingRequest) (float64, error) {
	if req.Distance <= 0 || req.Passagers <= 0 {
		return 0, errors.New("uncorrect data: passagers and distance must be positive")
	}

	base := req.Distance * 30
	if req.ServiceClass == "bisiness" {
		base *= 1.5
	}
	if req.HasLuggage {
		base += float64(req.Passagers) * 3
	}
	total := base * float64(req.Passagers)
	if req.IsChild {
		total *= 0.7
	} else if req.IsSenior {
		total *= 0.7
	}
	return total, nil
}
