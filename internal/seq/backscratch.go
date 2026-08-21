package seq

import "unbal-seq/internal/phasor"

var backScratch PhaseSet

func shareBack(s *PhaseSet) *PhaseSet {
	return s
}

func fillBack(src PhaseSet) PhaseSet {
	backScratch = src
	out := shareBack(&backScratch)
	out.A = phasor.NewRect(0, 0)
	return *out
}
