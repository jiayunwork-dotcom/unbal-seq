package seq

import (
	"unbal-seq/internal/phasor"
)

const DefaultTolerance = 1e-9

type Metrics struct {
	PositiveMag        float64 `json:"positive_mag"`
	NegativeMag        float64 `json:"negative_mag"`
	ZeroMag            float64 `json:"zero_mag"`
	NegativeToPositive float64 `json:"negative_to_positive"`
	ZeroToPositive     float64 `json:"zero_to_positive"`
	Balanced           bool    `json:"balanced"`
}

func BalanceMetrics(s Set, tol float64) Metrics {
	zeroMag, positiveMag, negativeMag := s.Magnitudes()
	return Metrics{
		PositiveMag:        positiveMag,
		NegativeMag:        negativeMag,
		ZeroMag:            zeroMag,
		NegativeToPositive: unbalanceRatio(negativeMag, positiveMag),
		ZeroToPositive:     unbalanceRatio(zeroMag, positiveMag),
		Balanced:           negativeMag <= tol && zeroMag <= tol,
	}
}

func unbalanceRatio(componentMag, positiveMag float64) float64 {
	if positiveMag == 0 {
		return 0
	}
	return componentMag / positiveMag
}

func (m Metrics) String() string {
	return "|V1|=" + phasor.FormatDegrees(m.PositiveMag) +
		" |V2|=" + phasor.FormatDegrees(m.NegativeMag) +
		" |V0|=" + phasor.FormatDegrees(m.ZeroMag) +
		" V2/V1=" + phasor.FormatDegrees(m.NegativeToPositive) +
		" V0/V1=" + phasor.FormatDegrees(m.ZeroToPositive) +
		" balanced=" + boolString(m.Balanced)
}

func boolString(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func PositiveEqualsPhaseMagnitude(s Set, refMag float64, tol float64) bool {
	return s.Positive.RelativeError(phasor.NewPolarUnchecked(refMag, 0)) <= tol
}

func NegativeBelowTolerance(s Set, tol float64) bool {
	return s.Negative.Mag() <= tol
}

func ZeroBelowTolerance(s Set, tol float64) bool {
	return s.Zero.Mag() <= tol
}
