package fault

import (
	"unbal-seq/internal/phasor"
)

type Result struct {
	FaultPhase      FaultPhase
	SequenceCurrent SequenceCurrents
	PhaseCurrents   [3]phasor.Phasor
	FaultCurrent    phasor.Phasor
	FaultPhaseDrop  phasor.Phasor
	Postfault       VoltageResult
}

func Solve(in Input) (Result, error) {
	if err := in.Validate(); err != nil {
		return Result{}, err
	}
	seq, err := FaultSequenceCurrent(in)
	if err != nil {
		return Result{}, err
	}
	phaseCurrents := SequenceCurrentsToPhase(seq)
	prefault := in.PrefaultPhaseVoltages()
	postfault := PostfaultPhaseVoltages(in, seq)
	drop := FaultPhaseVoltageDrop(prefault, postfault, in.FaultPhase)
	postSeq := PostfaultSequenceVoltages(in, seq)
	return Result{
		FaultPhase:      in.FaultPhase,
		SequenceCurrent: seq,
		PhaseCurrents:   phaseCurrents,
		FaultCurrent:    phaseCurrents[in.FaultPhase.Index()],
		FaultPhaseDrop:  drop,
		Postfault: VoltageResult{
			SequenceVoltages: postSeq,
			PhaseVoltages:    postfault,
			FaultPhaseDrop:   drop,
			Prefault:         prefault,
		},
	}, nil
}

func (r Result) PostfaultLineVoltages() [3]phasor.Phasor {
	return LineVoltages(r.Postfault.PhaseVoltages)
}

func (r Result) FaultCurrentMagnitude() float64 {
	return r.FaultCurrent.Mag()
}

func (r Result) FaultPhaseDropMagnitude() float64 {
	return r.FaultPhaseDrop.Mag()
}

func (r Result) PostfaultFaultPhaseVoltage() phasor.Phasor {
	return r.Postfault.PhaseVoltages[r.FaultPhase.Index()]
}

func (r Result) SequenceCurrentMagnitudes() (float64, float64, float64) {
	return SequenceCurrentMagnitudes(r.SequenceCurrent)
}

func (r Result) NonFaultedPhaseCount() int {
	return 2
}

func (r Result) FaultPhaseIndex() int {
	return r.FaultPhase.Index()
}

func (r Result) String() string {
	return ResultReport(r)
}
