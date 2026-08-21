package seq

import (
	"errors"
	"math"
	"testing"

	"unbal-seq/internal/phasor"
)

func TestSeqBalancedDegeneration(t *testing.T) {
	triplet := BalancedTriplet(10000)
	phases, err := triplet.Phasors()
	if err != nil {
		t.Fatal(err)
	}
	set := ToSequence(NewPhaseSet(phases))
	metrics := BalanceMetrics(set, DefaultTolerance)
	if !metrics.Balanced {
		t.Errorf("balanced input flagged unbalanced: |V2| = %.6g, |V0| = %.6g", metrics.NegativeMag, metrics.ZeroMag)
	}
	if !PositiveEqualsPhaseMagnitude(set, 10000, DefaultTolerance) {
		t.Errorf("|V1| = %.9f, want 10000", set.Positive.Mag())
	}
}

func TestSeqRoundTripClosure(t *testing.T) {
	a, _ := phasor.NewPolar(10000, 0)
	b, _ := phasor.NewPolar(4500, -100)
	c, _ := phasor.NewPolar(8000, 140)
	orig := NewPhaseSet([3]phasor.Phasor{a, b, c})
	err := RoundTripRelativeError(orig)
	if err > 1e-9 {
		t.Errorf("round-trip relative error = %.3g, want <= 1e-9", err)
	}
}

func TestSeqPhaseSwapMovesEnergy(t *testing.T) {
	a, _ := phasor.NewPolar(10000, 0)
	b, _ := phasor.NewPolar(5000, -110)
	c, _ := phasor.NewPolar(10000, 130)
	abc := NewPhaseSet([3]phasor.Phasor{a, b, c})
	acb := NewPhaseSet([3]phasor.Phasor{a, c, b})
	seqABC := ToSequence(abc)
	seqACB := ToSequence(acb)
	if !seqABC.Positive.AlmostEqual(seqACB.Negative, 1e-9) {
		t.Errorf("V1(abc) = %v, want V2(acb) = %v", seqABC.Positive, seqACB.Negative)
	}
	if !seqABC.Negative.AlmostEqual(seqACB.Positive, 1e-9) {
		t.Errorf("V2(abc) = %v, want V1(acb) = %v", seqABC.Negative, seqACB.Positive)
	}
}

func TestSeqSumEqualsTripleZeroSeq(t *testing.T) {
	a, _ := phasor.NewPolar(9000, 15)
	b, _ := phasor.NewPolar(6000, -95)
	c, _ := phasor.NewPolar(7500, 125)
	orig := NewPhaseSet([3]phasor.Phasor{a, b, c})
	set := ToSequence(orig)
	expected := orig.Sum()
	got := set.Zero.Scale(3)
	if !expected.AlmostEqual(got, 1e-9) {
		t.Errorf("Va+Vb+Vc = %v, want 3*V0 = %v", expected, got)
	}
}

func TestSeqLineModeZeroSeqRejected(t *testing.T) {
	ab, _ := phasor.NewPolar(10000, 0)
	bc, _ := phasor.NewPolar(10000, -120)
	ca, _ := phasor.NewPolar(12000, 100)
	triplet := phasor.NewTriplet(ab, bc, ca)
	if _, err := ModeLine.ValidateTriplet(triplet); !errors.Is(err, ErrLineZeroSeq) {
		t.Errorf("line mode with zero-sequence err = %v, want ErrLineZeroSeq", err)
	}
}

func TestSeqPhaseOrderRotationSense(t *testing.T) {
	set := BalancedSet(10000)
	phases := SequenceToPhase(set)
	ma, mb, mc := phases.A.Mag(), phases.B.Mag(), phases.C.Mag()
	if math.Abs(ma-10000) > 1e-6 || math.Abs(mb-10000) > 1e-6 || math.Abs(mc-10000) > 1e-6 {
		t.Errorf("phase magnitudes = %.3f, %.3f, %.3f, want all 10000", ma, mb, mc)
	}
	bLag := phases.B.PhaseDifferenceDeg(phases.A)
	cLead := phases.C.PhaseDifferenceDeg(phases.A)
	if math.Abs(bLag-(-120)) > 1e-6 {
		t.Errorf("phase b relative to a = %.9f deg, want -120", bLag)
	}
	if math.Abs(cLead-120) > 1e-6 {
		t.Errorf("phase c relative to a = %.9f deg, want +120", cLead)
	}
}

func TestSeqPurePositiveInverseEquidistant(t *testing.T) {
	set := BalancedSet(5773)
	phases := SequenceToPhase(set)
	pairs := [][2]phasor.Phasor{{phases.A, phases.B}, {phases.B, phases.C}, {phases.C, phases.A}}
	for i, pair := range pairs {
		diff := math.Abs(pair[0].PhaseDifferenceDeg(pair[1]))
		if math.Abs(diff-120) > 1e-6 {
			t.Errorf("pair %d phase separation = %.9f deg, want 120", i, diff)
		}
	}
}

func TestSeqPowerConsistency(t *testing.T) {
	va, _ := phasor.NewPolar(10000, 0)
	vb, _ := phasor.NewPolar(5000, -110)
	vc, _ := phasor.NewPolar(8000, 140)
	ia, _ := phasor.NewPolar(120, -25)
	ib, _ := phasor.NewPolar(60, -135)
	ic, _ := phasor.NewPolar(90, 115)
	vPhases := NewPhaseSet([3]phasor.Phasor{va, vb, vc})
	iPhases := NewPhaseSet([3]phasor.Phasor{ia, ib, ic})
	vSeq := ToSequence(vPhases)
	iSeq := ToSequence(iPhases)
	err := PowerConsistencyError(vSeq, iSeq)
	if err > 1e-9 {
		t.Errorf("3*(V0I0*+V1I1*+V2I2*) vs sum(Vphi Iphi*) relative error = %.3g, want <= 1e-9", err)
	}
}
