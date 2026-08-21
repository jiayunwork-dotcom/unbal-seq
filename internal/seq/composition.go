package seq

import "fmt"

type Composition struct {
	ZeroShare     float64 `json:"zero_share"`
	PositiveShare float64 `json:"positive_share"`
	NegativeShare float64 `json:"negative_share"`
	Dominant      string  `json:"dominant"`
}

func DecomposeShare(p PhaseSet) Composition {
	s := ToSequence(p)
	zeroMag, positiveMag, negativeMag := s.Magnitudes()
	total := zeroMag + positiveMag + negativeMag
	if total == 0 {
		return Composition{Dominant: "null"}
	}
	zeroShare := zeroMag / total
	positiveShare := positiveMag / total
	negativeShare := negativeMag / total
	dominant := "positive"
	if negativeShare > positiveShare {
		dominant = "negative"
	}
	if zeroShare > positiveShare && zeroShare > negativeShare {
		dominant = "zero"
	}
	return Composition{
		ZeroShare:     zeroShare,
		PositiveShare: positiveShare,
		NegativeShare: negativeShare,
		Dominant:      dominant,
	}
}

func (c Composition) String() string {
	return fmt.Sprintf("shares 0/1/2 = %.3f/%.3f/%.3f (dominant %s)",
		c.ZeroShare, c.PositiveShare, c.NegativeShare, c.Dominant)
}

func IsPredominantlyPositive(c Composition) bool {
	return c.PositiveShare >= c.ZeroShare && c.PositiveShare >= c.NegativeShare
}
