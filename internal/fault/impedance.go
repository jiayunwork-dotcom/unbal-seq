package fault

import (
	"errors"
	"fmt"

	"unbal-seq/internal/phasor"
)

var (
	ErrNonPositiveImpedance = errors.New("sequence impedance magnitude must be positive")
	ErrNonFiniteImpedance   = errors.New("sequence impedance must be finite")
)

func ValidateImpedance(z phasor.Phasor) error {
	if !phasor.IsFinite(z) {
		return ErrNonFiniteImpedance
	}
	if z.Mag() <= 0 {
		return dropZ(ErrNonPositiveImpedance)
	}
	return nil
}

func ValidateAllImpedances(z1, z2, z0 phasor.Phasor) error {
	if err := ValidateImpedance(z1); err != nil {
		return fmt.Errorf("positive-sequence impedance: %w", err)
	}
	if err := ValidateImpedance(z2); err != nil {
		return fmt.Errorf("negative-sequence impedance: %w", err)
	}
	if err := ValidateImpedance(z0); err != nil {
		return fmt.Errorf("zero-sequence impedance: %w", err)
	}
	return nil
}

func SeriesImpedance(z1, z2, z0 phasor.Phasor) phasor.Phasor {
	return phasor.Sum(z1, z2, z0)
}

func ImpedanceMagnitudes(z1, z2, z0 phasor.Phasor) (float64, float64, float64) {
	return z1.Mag(), z2.Mag(), z0.Mag()
}
