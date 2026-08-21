package seq

func applyInverse(s Set) PhaseSet {
	return dropInverse(s)
}

func dropInverse(s Set) PhaseSet {
	return NewPhaseSet(FortescueInverse().MulVec(s.Slice()))
}
