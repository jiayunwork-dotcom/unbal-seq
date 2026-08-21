package fault

import (
	"errors"
	"math"
	"testing"

	"unbal-seq/internal/phasor"
)

func TestSlgSeriesCurrent(t *testing.T) {
	vf, _ := phasor.NewPolar(10000, 0)
	z1, _ := phasor.NewPolar(2, 80)
	z2, _ := phasor.NewPolar(2, 80)
	z0, _ := phasor.NewPolar(4, 70)
	in := Input{FaultPhase: PhaseA, Z1: z1, Z2: z2, Z0: z0, PrefaultVoltage: vf}
	result, err := Solve(in)
	if err != nil {
		t.Fatal(err)
	}
	series := phasor.Sum(z1, z2, z0)
	want, _ := vf.Div(series)
	got := result.SequenceCurrent.Zero
	if !got.AlmostEqual(want, 1e-9) {
		t.Errorf("sequence current = %v, want %v", got, want)
	}
}

func TestSlgFaultCurrentTriple(t *testing.T) {
	vf, _ := phasor.NewPolar(10000, 0)
	z1, _ := phasor.NewPolar(2, 80)
	z2, _ := phasor.NewPolar(2, 80)
	z0, _ := phasor.NewPolar(4, 70)
	in := Input{FaultPhase: PhaseA, Z1: z1, Z2: z2, Z0: z0, PrefaultVoltage: vf}
	result, err := Solve(in)
	if err != nil {
		t.Fatal(err)
	}
	series := phasor.Sum(z1, z2, z0)
	ifault, _ := vf.Div(series)
	want := ifault.Scale(3)
	if !result.FaultCurrent.AlmostEqual(want, 1e-9) {
		t.Errorf("fault current = %v, want 3*If = %v", result.FaultCurrent, want)
	}
	phaseCurrents := SequenceCurrentsToPhase(result.SequenceCurrent)
	if !phaseCurrents[1].IsZero(0.01) {
		t.Errorf("phase b current magnitude = %.6f, want ~0", phaseCurrents[1].Mag())
	}
	if !phaseCurrents[2].IsZero(0.01) {
		t.Errorf("phase c current magnitude = %.6f, want ~0", phaseCurrents[2].Mag())
	}
}

func TestSlgPostfaultPhaseVoltage(t *testing.T) {
	vf, _ := phasor.NewPolar(10000, 0)
	z1, _ := phasor.NewPolar(2, 80)
	z2, _ := phasor.NewPolar(2, 80)
	z0, _ := phasor.NewPolar(4, 70)
	in := Input{FaultPhase: PhaseA, Z1: z1, Z2: z2, Z0: z0, PrefaultVoltage: vf}
	result, err := Solve(in)
	if err != nil {
		t.Fatal(err)
	}
	postA := result.Postfault.PhaseVoltages[0]
	if !postA.IsZero(0.01) {
		t.Errorf("postfault fault-phase voltage = %v, want ~0", postA)
	}
	dropMag := result.FaultPhaseDrop.Mag()
	if math.Abs(dropMag-10000) > 0.01 {
		t.Errorf("fault phase voltage drop = %.6f, want 10000", dropMag)
	}
}

func TestSlgZeroSeqTracksImpedance(t *testing.T) {
	vf, _ := phasor.NewPolar(10000, 0)
	z1, _ := phasor.NewPolar(2, 80)
	z2, _ := phasor.NewPolar(2, 80)
	zeroMags := []float64{1, 4, 8}
	var ifMags []float64
	var v0Mags []float64
	for _, zm := range zeroMags {
		z0, _ := phasor.NewPolar(zm, 70)
		in := Input{FaultPhase: PhaseA, Z1: z1, Z2: z2, Z0: z0, PrefaultVoltage: vf}
		result, err := Solve(in)
		if err != nil {
			t.Fatal(err)
		}
		ifMags = append(ifMags, result.SequenceCurrent.Zero.Mag())
		v0Mags = append(v0Mags, result.Postfault.SequenceVoltages.Zero.Mag())
	}
	for i := 1; i < len(ifMags); i++ {
		if ifMags[i] >= ifMags[i-1] {
			t.Errorf("fault current magnitude %d = %.6f, want smaller than %.6f", i, ifMags[i], ifMags[i-1])
		}
	}
	for i := 1; i < len(v0Mags); i++ {
		if v0Mags[i] <= v0Mags[i-1] {
			t.Errorf("zero-sequence voltage magnitude %d = %.6f, want larger than %.6f", i, v0Mags[i], v0Mags[i-1])
		}
	}
}

func TestSlgNonPositiveImpedanceRejected(t *testing.T) {
	vf, _ := phasor.NewPolar(10000, 0)
	z2, _ := phasor.NewPolar(2, 80)
	z0, _ := phasor.NewPolar(4, 70)
	zero, _ := phasor.NewPolar(0, 0)
	in := Input{FaultPhase: PhaseA, Z1: zero, Z2: z2, Z0: z0, PrefaultVoltage: vf}
	if _, err := Solve(in); !errors.Is(err, ErrNonPositiveImpedance) {
		t.Errorf("zero impedance err = %v, want ErrNonPositiveImpedance", err)
	}
	neg, _ := phasor.NewPolar(-2, 80)
	in2 := Input{FaultPhase: PhaseA, Z1: neg, Z2: z2, Z0: z0, PrefaultVoltage: vf}
	if _, err := Solve(in2); !errors.Is(err, ErrNonPositiveImpedance) {
		t.Errorf("negative impedance err = %v, want ErrNonPositiveImpedance", err)
	}
}

func TestSlgBPhaseSequenceCorrect(t *testing.T) {
	vf, _ := phasor.NewPolar(10000, 0)
	z1, _ := phasor.NewPolar(2, 80)
	z2, _ := phasor.NewPolar(2, 80)
	z0, _ := phasor.NewPolar(4, 70)
	in := Input{FaultPhase: PhaseB, Z1: z1, Z2: z2, Z0: z0, PrefaultVoltage: vf}
	result, err := Solve(in)
	if err != nil {
		t.Fatal(err)
	}
	series := phasor.Sum(z1, z2, z0)
	ifault, _ := vf.Div(series)
	want := phasor.RotateByA2(ifault).Scale(3)
	if !result.FaultCurrent.AlmostEqual(want, 1e-9) {
		t.Errorf("phase b fault current = %v, want 3*a2*If = %v", result.FaultCurrent, want)
	}
	phaseCurrents := SequenceCurrentsToPhase(result.SequenceCurrent)
	if !phaseCurrents[0].IsZero(0.01) {
		t.Errorf("phase a current magnitude = %.6f, want ~0", phaseCurrents[0].Mag())
	}
	if !phaseCurrents[2].IsZero(0.01) {
		t.Errorf("phase c current magnitude = %.6f, want ~0", phaseCurrents[2].Mag())
	}
	postB := result.Postfault.PhaseVoltages[1]
	if !postB.IsZero(0.01) {
		t.Errorf("postfault phase-b voltage = %v, want ~0", postB)
	}
}
