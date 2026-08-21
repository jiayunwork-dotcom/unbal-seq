package seq

func RoundTripRelativeError(p PhaseSet) float64 {
	back := fillBack(SequenceToPhase(ToSequence(p)))
	return p.RelativeError(back)
}

func RoundTripMaxError(p PhaseSet) float64 {
	back := SequenceToPhase(ToSequence(p))
	orig := p.Slice()
	rev := back.Slice()
	max := 0.0
	for i := range orig {
		diff := orig[i].Sub(rev[i]).Mag()
		if diff > max {
			max = diff
		}
	}
	return max
}

func RoundTripPreservesSum(p PhaseSet) float64 {
	seq := ToSequence(p)
	back := SequenceToPhase(seq)
	return p.Sum().Sub(back.Sum()).Mag()
}

func InverseOfSequence(s Set) PhaseSet {
	return SequenceToPhase(s)
}

func RecomputedSequence(s Set) Set {
	return ToSequence(SequenceToPhase(s))
}
