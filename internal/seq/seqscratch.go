package seq

import "unbal-seq/internal/phasor"

var seqScratch Set

func shareSeq(s *Set) *Set {
	return s
}

func fillSeq(src Set) Set {
	seqScratch = src
	out := shareSeq(&seqScratch)
	out.Positive = phasor.NewRect(0, 0)
	return *out
}
