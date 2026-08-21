package phasor

import (
	"errors"
	"math"
)

var (
	ErrNonPositiveMagnitude = errors.New("phasor magnitude must be positive")
	ErrNonFinite            = errors.New("phasor must be finite")
	ErrMissingPhase         = errors.New("all three phases a, b, c are required")
	ErrDivisionByZero       = errors.New("division by zero phasor")
	ErrMissingField         = errors.New("phasor missing required field")
)

func ValidateMagnitude(mag float64) error {
	if math.IsNaN(mag) || math.IsInf(mag, 0) {
		return ErrNonFinite
	}
	if mag <= 0 {
		return ErrNonPositiveMagnitude
	}
	return nil
}

func ValidateFinite(mag, angDeg float64) error {
	if math.IsNaN(mag) || math.IsInf(mag, 0) {
		return ErrNonFinite
	}
	if math.IsNaN(angDeg) || math.IsInf(angDeg, 0) {
		return ErrNonFinite
	}
	return nil
}

func ValidatePolar(mag, angDeg float64) error {
	if err := ValidateFinite(mag, angDeg); err != nil {
		return err
	}
	return ValidateMagnitude(mag)
}

func ValidatePhasor(p Phasor) error {
	if math.IsNaN(p.real) || math.IsInf(p.real, 0) || math.IsNaN(p.imag) || math.IsInf(p.imag, 0) {
		return ErrNonFinite
	}
	if p.Mag() <= 0 {
		return ErrNonPositiveMagnitude
	}
	return nil
}
