package seq

import (
	"unbal-seq/internal/phasor"
)

type PhaseSet struct {
	A phasor.Phasor
	B phasor.Phasor
	C phasor.Phasor
}

func NewPhaseSet(phases [3]phasor.Phasor) PhaseSet {
	return PhaseSet{A: phases[0], B: phases[1], C: phases[2]}
}

func (p PhaseSet) Slice() [3]phasor.Phasor {
	return [3]phasor.Phasor{p.A, p.B, p.C}
}

func (p PhaseSet) Sum() phasor.Phasor {
	return phasor.Sum(p.A, p.B, p.C)
}

func (p PhaseSet) MaxMagnitude() float64 {
	ps := p.Slice()
	return phasor.MaxMagnitude(ps[:])
}

func (p PhaseSet) RelativeError(q PhaseSet) float64 {
	as := p.Slice()
	bs := q.Slice()
	max := 0.0
	for i := range as {
		if err := as[i].RelativeError(bs[i]); err > max {
			max = err
		}
	}
	return max
}

func ToSequence(p PhaseSet) Set {
	seqSlice := FortescueTransform().MulVec(p.Slice())
	return applyPositive(NewSet(seqSlice[0], seqSlice[1], seqSlice[2]))
}

func PositiveSequenceOnly(s Set) Set {
	return NewSet(s.Zero, s.Positive, phasor.NewRect(0, 0))
}

func NegativeSequenceOnly(s Set) Set {
	return NewSet(s.Zero, phasor.NewRect(0, 0), s.Negative)
}
