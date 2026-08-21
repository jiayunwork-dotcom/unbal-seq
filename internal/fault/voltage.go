package fault

import (
	"unbal-seq/internal/phasor"
)

type VoltageResult struct {
	SequenceVoltages SequenceCurrents `json:"sequence_voltages"`
	PhaseVoltages    [3]phasor.Phasor `json:"phase_voltages"`
	FaultPhaseDrop   phasor.Phasor    `json:"fault_phase_drop"`
	Prefault         [3]phasor.Phasor `json:"prefault_phase_voltages"`
}

func PostfaultSequenceVoltages(in Input, seq SequenceCurrents) SequenceCurrents {
	positive := in.PrefaultVoltage.Sub(in.Z1.Mul(seq.Positive))
	negative := in.Z2.Mul(seq.Negative).Neg()
	zero := in.Z0.Mul(seq.Zero).Neg()
	return SequenceCurrents{Zero: zero, Positive: positive, Negative: negative}
}

func PostfaultPhaseVoltages(in Input, seq SequenceCurrents) [3]phasor.Phasor {
	post := PostfaultSequenceVoltages(in, seq)
	return SequenceCurrentsToPhase(post)
}

func FaultPhaseVoltageDrop(prefault [3]phasor.Phasor, postfault [3]phasor.Phasor, phase FaultPhase) phasor.Phasor {
	idx := phase.Index()
	return prefault[idx].Sub(postfault[idx])
}

func PrefaultPhaseVoltages(in Input) [3]phasor.Phasor {
	return in.PrefaultPhaseVoltages()
}

func SequenceVoltageMagnitudes(s SequenceCurrents) (float64, float64, float64) {
	return s.Zero.Mag(), s.Positive.Mag(), s.Negative.Mag()
}

func (v VoltageResult) FaultPhaseVoltage() phasor.Phasor {
	return v.PhaseVoltages[0]
}

func (v VoltageResult) OtherPhaseVoltages() (phasor.Phasor, phasor.Phasor) {
	return v.PhaseVoltages[1], v.PhaseVoltages[2]
}

func (v VoltageResult) PrefaultMagnitudes() (float64, float64, float64) {
	return v.Prefault[0].Mag(), v.Prefault[1].Mag(), v.Prefault[2].Mag()
}

func (v VoltageResult) PostfaultMagnitudes() (float64, float64, float64) {
	return v.PhaseVoltages[0].Mag(), v.PhaseVoltages[1].Mag(), v.PhaseVoltages[2].Mag()
}
