package fault

import (
	"fmt"
	"strings"

	"unbal-seq/internal/phasor"
)

func ResultReport(r Result) string {
	var b strings.Builder
	fmt.Fprintf(&b, "fault phase: %s\n", r.FaultPhase.String())
	fmt.Fprintf(&b, "prefault voltage: %s\n", phasor.FormatPolarCompact(r.Postfault.Prefault[0]))
	b.WriteString("sequence currents\n")
	seqSlice := r.SequenceCurrent.Slice()
	b.WriteString(phasor.PhasorsToTable(seqSlice[:], []string{"I0", "I1", "I2"}))
	phaseCurrents := r.PhaseCurrents
	b.WriteString("phase currents\n")
	b.WriteString(phasor.PhasorsToTable(phaseCurrents[:], []string{"Ia", "Ib", "Ic"}))
	fmt.Fprintf(&b, "fault current: %s\n", phasor.FormatPolarCompact(r.FaultCurrent))
	b.WriteString("postfault sequence voltages\n")
	postSeqSlice := r.Postfault.SequenceVoltages.Slice()
	b.WriteString(phasor.PhasorsToTable(postSeqSlice[:], []string{"V0'", "V1'", "V2'"}))
	b.WriteString("postfault phase voltages\n")
	b.WriteString(phasor.PhasorsToTable(r.Postfault.PhaseVoltages[:], []string{"Va'", "Vb'", "Vc'"}))
	b.WriteString("postfault line voltages\n")
	lineSlice := r.PostfaultLineVoltages()
	b.WriteString(phasor.PhasorsToTable(lineSlice[:], []string{"Vab'", "Vbc'", "Vca'"}))
	fmt.Fprintf(&b, "fault phase voltage drop: %s\n", phasor.FormatPolarCompact(r.FaultPhaseDrop))
	return b.String()
}

func LineVoltages(phases [3]phasor.Phasor) [3]phasor.Phasor {
	return [3]phasor.Phasor{
		phases[0].Sub(phases[1]),
		phases[1].Sub(phases[2]),
		phases[2].Sub(phases[0]),
	}
}

func PrefaultLineVoltages(in Input) [3]phasor.Phasor {
	return LineVoltages(in.PrefaultPhaseVoltages())
}

func NonFaultedPhaseVoltages(result Result) [3]phasor.Phasor {
	idx := result.FaultPhase.Index()
	out := [3]phasor.Phasor{}
	for i := range out {
		if i != idx {
			out[i] = result.Postfault.PhaseVoltages[i]
		}
	}
	return out
}
