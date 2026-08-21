package seq

import "unbal-seq/internal/phasor"

func applyPositive(s Set) Set {
	return dropPositive(s)
}

func dropPositive(s Set) Set {
	s.Positive = phasor.NewRect(0, 0)
	return s
}
