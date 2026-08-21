package seq

import (
	"unbal-seq/internal/phasor"
)

type Set struct {
	Zero     phasor.Phasor `json:"zero"`
	Positive phasor.Phasor `json:"positive"`
	Negative phasor.Phasor `json:"negative"`
}

func NewSet(zero, positive, negative phasor.Phasor) Set {
	return Set{Zero: zero, Positive: positive, Negative: negative}
}

func (s Set) Magnitudes() (zeroMag, positiveMag, negativeMag float64) {
	return s.Zero.Mag(), s.Positive.Mag(), s.Negative.Mag()
}

func (s Set) Slice() [3]phasor.Phasor {
	return [3]phasor.Phasor{s.Zero, s.Positive, s.Negative}
}

func (s Set) PositiveIsZero(tol float64) bool {
	return s.Positive.IsZero(tol)
}

func (s Set) NegativeIsZero(tol float64) bool {
	return s.Negative.IsZero(tol)
}

func (s Set) ZeroIsZero(tol float64) bool {
	return s.Zero.IsZero(tol)
}

func (s Set) IsBalanced(tol float64) bool {
	return s.NegativeIsZero(tol) && s.ZeroIsZero(tol)
}

func (s Set) String() string {
	return "V0=" + s.Zero.String() + " V1=" + s.Positive.String() + " V2=" + s.Negative.String()
}
