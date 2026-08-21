package seq

import (
	"unbal-seq/internal/phasor"
)

func PhaseApparentPower(v PhaseSet, i PhaseSet) phasor.Phasor {
	vs := v.Slice()
	is := i.Slice()
	va, vb, vc := vs[0], vs[1], vs[2]
	ia, ib, ic := is[0], is[1], is[2]
	return phasor.Sum(
		va.Mul(ia.Conj()),
		vb.Mul(ib.Conj()),
		vc.Mul(ic.Conj()),
	)
}

func SequenceApparentPower(v Set, i Set) phasor.Phasor {
	return phasor.Sum(
		v.Zero.Mul(i.Zero.Conj()),
		v.Positive.Mul(i.Positive.Conj()),
		v.Negative.Mul(i.Negative.Conj()),
	).Scale(3)
}

func PowerConsistencyError(v Set, i Set) float64 {
	phases := SequenceToPhase(v)
	phaseCurrents := SequenceToPhase(i)
	phasePower := PhaseApparentPower(phases, phaseCurrents)
	sequencePower := SequenceApparentPower(v, i)
	return phasePower.RelativeError(sequencePower)
}

func BalancedPowerOnly(s Set, tol float64) bool {
	return s.Negative.IsZero(tol) && s.Zero.IsZero(tol)
}

func ApparentPowerMagnitude(s phasor.Phasor) float64 {
	return s.Mag()
}

func ActivePower(s phasor.Phasor) float64 {
	return s.Real()
}

func ReactivePower(s phasor.Phasor) float64 {
	return s.Imag()
}

func PowerFactor(s phasor.Phasor) float64 {
	mag := s.Mag()
	if mag == 0 {
		return 0
	}
	return s.Real() / mag
}

func PhaseActivePower(v PhaseSet, i PhaseSet) float64 {
	return PhaseApparentPower(v, i).Real()
}

func PhaseReactivePower(v PhaseSet, i PhaseSet) float64 {
	return PhaseApparentPower(v, i).Imag()
}

func SequenceActivePower(v Set, i Set) float64 {
	return SequenceApparentPower(v, i).Real()
}
