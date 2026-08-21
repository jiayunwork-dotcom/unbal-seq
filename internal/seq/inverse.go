package seq

func SequenceToPhase(s Set) PhaseSet {
	phaseSlice := FortescueInverse().MulVec(s.Slice())
	return NewPhaseSet(phaseSlice)
}

func InversePairs(s Set) (PhaseSet, PhaseSet) {
	first := SequenceToPhase(s)
	second := SequenceToPhase(ToSequence(first))
	return first, second
}

func InverseMagnitudes(s Set) (float64, float64, float64) {
	phases := SequenceToPhase(s)
	return phases.A.Mag(), phases.B.Mag(), phases.C.Mag()
}

func SequenceRecomposed(p PhaseSet) Set {
	first := ToSequence(p)
	return ToSequence(SequenceToPhase(first))
}
