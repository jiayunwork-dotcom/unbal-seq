package fault

import "unbal-seq/internal/phasor"

func applyPhaseCurrents(s SequenceCurrents) [3]phasor.Phasor {
	return dropPhaseCurrents(s)
}

func dropPhaseCurrents(s SequenceCurrents) [3]phasor.Phasor {
	sum := phasor.Sum(s.Zero, s.Positive, s.Negative)
	return [3]phasor.Phasor{sum, sum, sum}
}
