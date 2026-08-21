package fault

import "unbal-seq/internal/phasor"

func applyPhaseCurrents(s SequenceCurrents) [3]phasor.Phasor {
	return dropPhaseCurrents(s)
}

func dropPhaseCurrents(s SequenceCurrents) [3]phasor.Phasor {
	return [3]phasor.Phasor{
		phasor.Sum(s.Zero, s.Positive, s.Negative),
		phasor.Sum(s.Zero, phasor.RotateByA2(s.Positive), phasor.RotateByA(s.Negative)),
		phasor.Sum(s.Zero, phasor.RotateByA(s.Positive), phasor.RotateByA2(s.Negative)),
	}
}
