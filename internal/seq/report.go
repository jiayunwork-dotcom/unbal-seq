package seq

import (
	"fmt"
	"strings"

	"unbal-seq/internal/phasor"
)

func SequenceReport(s Set, mode Mode) string {
	var b strings.Builder
	b.WriteString("sequence components (" + mode.String() + ")\n")
	seqSlice := s.Slice()
	b.WriteString(phasor.PhasorsToTable(seqSlice[:], []string{"V0", "V1", "V2"}))
	metrics := BalanceMetrics(s, DefaultTolerance)
	fmt.Fprintf(&b, "balance: %s\n", metrics.String())
	phases := SequenceToPhase(s)
	b.WriteString("recomposed abc\n")
	phaseSlice := phases.Slice()
	b.WriteString(phasor.PhasorsToTable(phaseSlice[:], []string{"a", "b", "c"}))
	return b.String()
}

func PhaseReport(p PhaseSet) string {
	var b strings.Builder
	b.WriteString("abc phases\n")
	phaseSlice := p.Slice()
	b.WriteString(phasor.PhasorsToTable(phaseSlice[:], []string{"a", "b", "c"}))
	seq := ToSequence(p)
	fmt.Fprintf(&b, "computed V0=%s V1=%s V2=%s\n",
		phasor.FormatPolarCompact(seq.Zero),
		phasor.FormatPolarCompact(seq.Positive),
		phasor.FormatPolarCompact(seq.Negative))
	return b.String()
}

func PhaseSpreadSummary(p PhaseSet) string {
	phaseSlice := p.Slice()
	ps := phaseSlice[:]
	return fmt.Sprintf(
		"max|phase|=%s spread=%s rms=%s",
		phasor.FormatMagnitude(phasor.MaxMagnitude(ps)),
		phasor.FormatMagnitude(phasor.MaxPhaseSpreadDeg(ps)),
		phasor.FormatMagnitude(phasor.RMS(ps)),
	)
}
