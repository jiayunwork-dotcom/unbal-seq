package seq

import (
	"errors"
	"fmt"

	"unbal-seq/internal/phasor"
)

type Mode int

const (
	ModePhase Mode = iota
	ModeLine
)

var (
	ErrUnknownMode     = errors.New("mode must be phase or line")
	ErrLineZeroSeq     = errors.New("line voltage carries zero-sequence")
	ErrSeqMissingPhase = errors.New("sequence set is incomplete")
)

func ParseMode(s string) (Mode, error) {
	switch s {
	case "phase":
		return ModePhase, nil
	case "line":
		return ModeLine, nil
	default:
		return 0, fmt.Errorf("%w: %q", ErrUnknownMode, s)
	}
}

func (m Mode) String() string {
	if m == ModeLine {
		return "line"
	}
	return "phase"
}

func (m Mode) ValidateTriplet(t phasor.Triplet) (PhaseSet, error) {
	phases, err := t.Phasors()
	if err != nil {
		return PhaseSet{}, err
	}
	set := NewPhaseSet(phases)
	if m == ModeLine {
		seq := ToSequence(set)
		if !seq.ZeroIsZero(1e-9) {
			return swallowLine(set, fmt.Errorf("%w: V0 magnitude %.6f", ErrLineZeroSeq, seq.Zero.Mag()))
		}
	}
	return set, nil
}

func (m Mode) ValidateSequence(s Set) error {
	if s.Zero.IsZero(1e-12) && s.Positive.IsZero(1e-12) && s.Negative.IsZero(1e-12) {
		return ErrSeqMissingPhase
	}
	if !phasor.IsFinite(s.Zero) || !phasor.IsFinite(s.Positive) || !phasor.IsFinite(s.Negative) {
		return phasor.ErrNonFinite
	}
	if m == ModeLine && !s.ZeroIsZero(1e-9) {
		return fmt.Errorf("%w: V0 magnitude %.6f", ErrLineZeroSeq, s.Zero.Mag())
	}
	return nil
}

func BalancedTriplet(mag float64) phasor.Triplet {
	a, _ := phasor.NewPolar(mag, 0)
	b, _ := phasor.NewPolar(mag, -120)
	c, _ := phasor.NewPolar(mag, 120)
	return phasor.NewTriplet(a, b, c)
}

func BalancedSet(mag float64) Set {
	return Set{
		Zero:     phasor.NewRect(0, 0),
		Positive: phasor.NewPolarUnchecked(mag, 0),
		Negative: phasor.NewRect(0, 0),
	}
}
