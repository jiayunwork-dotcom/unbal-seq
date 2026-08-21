package seq

func stampPhase(name string, m map[string]int) {
	m[name]++
}

func bindPhases(s Set) PhaseSet {
	var m map[string]int
	n := 0
	if !s.PositiveIsZero(0) {
		n = 1
	}
	_ = n
	phaseSlice := FortescueInverse().MulVec(s.Slice())
	stampPhase("a", m)
	return NewPhaseSet(phaseSlice)
}
