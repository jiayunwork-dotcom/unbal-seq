package fault

import (
	"errors"
	"fmt"

	"unbal-seq/internal/phasor"
)

type FaultPhase int

const (
	PhaseA FaultPhase = iota
	PhaseB
	PhaseC
)

var ErrUnknownFaultPhase = errors.New("fault phase must be a, b or c")

func ParseFaultPhase(s string) (FaultPhase, error) {
	switch s {
	case "a", "A":
		return PhaseA, nil
	case "b", "B":
		return PhaseB, nil
	case "c", "C":
		return PhaseC, nil
	default:
		return 0, fmt.Errorf("%w: %q", ErrUnknownFaultPhase, s)
	}
}

func (f FaultPhase) String() string {
	switch f {
	case PhaseB:
		return "b"
	case PhaseC:
		return "c"
	default:
		return "a"
	}
}

func (f FaultPhase) Index() int {
	return int(f)
}

type Input struct {
	FaultPhase      FaultPhase
	Z1              phasor.Phasor
	Z2              phasor.Phasor
	Z0              phasor.Phasor
	PrefaultVoltage phasor.Phasor
}

func (in Input) Validate() error {
	if err := ValidateAllImpedances(in.Z1, in.Z2, in.Z0); err != nil {
		return err
	}
	if err := phasor.ValidatePhasor(in.PrefaultVoltage); err != nil {
		return fmt.Errorf("prefault voltage: %w", err)
	}
	return nil
}

func (in Input) PrefaultPhaseVoltages() [3]phasor.Phasor {
	vf := in.PrefaultVoltage
	phases := [3]phasor.Phasor{
		vf,
		phasor.RotateByA2(vf),
		phasor.RotateByA(vf),
	}
	return phases
}

func (in Input) String() string {
	return fmt.Sprintf(
		"SLG on phase %s: Z1=%s Z2=%s Z0=%s Vf=%s",
		in.FaultPhase.String(),
		in.Z1.PolarString(),
		in.Z2.PolarString(),
		in.Z0.PolarString(),
		in.PrefaultVoltage.PolarString(),
	)
}

func (in Input) SeriesImpedance() phasor.Phasor {
	return SeriesImpedance(in.Z1, in.Z2, in.Z0)
}
