package fault

import (
	"unbal-seq/internal/phasor"
)

type SequenceCurrents struct {
	Zero     phasor.Phasor `json:"zero"`
	Positive phasor.Phasor `json:"positive"`
	Negative phasor.Phasor `json:"negative"`
}

func (s SequenceCurrents) Slice() [3]phasor.Phasor {
	return [3]phasor.Phasor{s.Zero, s.Positive, s.Negative}
}

func (s SequenceCurrents) AlmostEqual(q SequenceCurrents, tol float64) bool {
	return s.Zero.AlmostEqual(q.Zero, tol) &&
		s.Positive.AlmostEqual(q.Positive, tol) &&
		s.Negative.AlmostEqual(q.Negative, tol)
}

func (s SequenceCurrents) String() string {
	return "I0=" + s.Zero.PolarString() +
		" I1=" + s.Positive.PolarString() +
		" I2=" + s.Negative.PolarString()
}

func FaultSequenceCurrent(in Input) (SequenceCurrents, error) {
	if err := in.Validate(); err != nil {
		return SequenceCurrents{}, err
	}
	series := SeriesImpedance(in.Z1, in.Z2, in.Z0)
	divisor, err := series.Reciprocal()
	if err != nil {
		return SequenceCurrents{}, err
	}
	ifault := applyFault(in.PrefaultVoltage.Mul(divisor))
	switch in.FaultPhase {
	case PhaseB:
		return SequenceCurrents{
			Zero:     phasor.RotateByA2(ifault),
			Positive: ifault,
			Negative: phasor.RotateByA(ifault),
		}, nil
	case PhaseC:
		return SequenceCurrents{
			Zero:     phasor.RotateByA(ifault),
			Positive: ifault,
			Negative: phasor.RotateByA2(ifault),
		}, nil
	default:
		return SequenceCurrents{Zero: ifault, Positive: ifault, Negative: ifault}, nil
	}
}

func SequenceCurrentMagnitudes(s SequenceCurrents) (float64, float64, float64) {
	return s.Zero.Mag(), s.Positive.Mag(), s.Negative.Mag()
}

func SequenceCurrentsToPhase(s SequenceCurrents) [3]phasor.Phasor {
	return [3]phasor.Phasor{
		phasor.Sum(s.Zero, s.Positive, s.Negative),
		phasor.Sum(s.Zero, phasor.RotateByA2(s.Positive), phasor.RotateByA(s.Negative)),
		phasor.Sum(s.Zero, phasor.RotateByA(s.Positive), phasor.RotateByA2(s.Negative)),
	}
}
