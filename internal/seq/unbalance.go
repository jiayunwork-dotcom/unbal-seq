package seq

import "fmt"

type UnbalanceAnalysis struct {
	NegativeRatio float64 `json:"negative_ratio"`
	ZeroRatio     float64 `json:"zero_ratio"`
	Degree        string  `json:"degree"`
}

func AnalyzeUnbalance(s Set, tol float64) UnbalanceAnalysis {
	metrics := BalanceMetrics(s, tol)
	negativeRatio := unbalanceRatio(metrics.NegativeMag, metrics.PositiveMag)
	zeroRatio := unbalanceRatio(metrics.ZeroMag, metrics.PositiveMag)
	degree := "balanced"
	if negativeRatio > tol || zeroRatio > tol {
		degree = "unbalanced"
	}
	if negativeRatio > 0.05 || zeroRatio > 0.05 {
		degree = "severely unbalanced"
	}
	return UnbalanceAnalysis{
		NegativeRatio: negativeRatio,
		ZeroRatio:     zeroRatio,
		Degree:        degree,
	}
}

func (a UnbalanceAnalysis) String() string {
	return fmt.Sprintf("V2/V1=%.4f V0/V1=%.4f (%s)", a.NegativeRatio, a.ZeroRatio, a.Degree)
}

func PositiveSequenceShare(s Set) float64 {
	zeroMag, positiveMag, negativeMag := s.Magnitudes()
	total := zeroMag + positiveMag + negativeMag
	if total == 0 {
		return 0
	}
	return positiveMag / total
}

func NegativeSequenceShare(s Set) float64 {
	zeroMag, positiveMag, negativeMag := s.Magnitudes()
	total := zeroMag + positiveMag + negativeMag
	if total == 0 {
		return 0
	}
	return negativeMag / total
}
