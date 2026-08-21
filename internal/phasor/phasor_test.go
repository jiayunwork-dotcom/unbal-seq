package phasor

import (
	"encoding/json"
	"errors"
	"math"
	"testing"
)

func TestPhasorPolarRectRoundtrip(t *testing.T) {
	cases := []float64{0, 30, 45, 90, -120, 120, 210, 250}
	for _, deg := range cases {
		p, err := NewPolar(100, deg)
		if err != nil {
			t.Fatalf("NewPolar(100, %.0f) unexpected error: %v", deg, err)
		}
		gotMag := p.Mag()
		gotAng := p.AngDeg()
		if math.Abs(gotMag-100) > 1e-9 {
			t.Errorf("mag after roundtrip = %.12f, want 100", gotMag)
		}
		angleDiff := math.Mod(math.Abs(gotAng-deg)+180, 360) - 180
		if math.Abs(angleDiff) > 1e-9 {
			t.Errorf("angle after roundtrip = %.12f, want %.12f", gotAng, deg)
		}
	}
}

func TestPhasorRotationFactor(t *testing.T) {
	if !RotationAIsUnit() {
		t.Errorf("|A| = %.12f, want 1", A.Mag())
	}
	if !RotationA2IsUnit() {
		t.Errorf("|A2| = %.12f, want 1", A2.Mag())
	}
	if !RotationAIs120Degrees() {
		t.Errorf("angle(A) = %.9f, want 120", A.AngDeg())
	}
	if !RotationA2Is240Degrees() {
		t.Errorf("angle(A2) = %.9f, want 240", A2.AngDeg())
	}
	cube := A.Mul(A).Mul(A)
	if !cube.AlmostEqual(NewRect(1, 0), 1e-9) {
		t.Errorf("A^3 = %v, want 1", cube)
	}
	sum := CubeRootsUnitySum()
	if !sum.AlmostEqual(NewRect(0, 0), 1e-9) {
		t.Errorf("1 + A + A2 = %v, want 0", sum)
	}
}

func TestPhasorRotationMovesBy120(t *testing.T) {
	p, err := NewPolar(10, 0)
	if err != nil {
		t.Fatal(err)
	}
	rotated := RotateByA(p)
	if math.Abs(rotated.Mag()-10) > 1e-9 {
		t.Errorf("rotated mag = %.12f, want 10", rotated.Mag())
	}
	if math.Abs(rotated.AngDeg()-120) > 1e-9 {
		t.Errorf("rotated angle = %.12f, want 120", rotated.AngDeg())
	}
}

func TestPhasorValidationRejectsBadInput(t *testing.T) {
	if _, err := NewPolar(-1, 0); !errors.Is(err, ErrNonPositiveMagnitude) {
		t.Errorf("negative magnitude err = %v, want ErrNonPositiveMagnitude", err)
	}
	if _, err := NewPolar(0, 30); !errors.Is(err, ErrNonPositiveMagnitude) {
		t.Errorf("zero magnitude err = %v, want ErrNonPositiveMagnitude", err)
	}
	if _, err := NewPolar(math.NaN(), 0); !errors.Is(err, ErrNonFinite) {
		t.Errorf("NaN magnitude err = %v, want ErrNonFinite", err)
	}
	if _, err := NewPolar(1, math.NaN()); !errors.Is(err, ErrNonFinite) {
		t.Errorf("NaN angle err = %v, want ErrNonFinite", err)
	}
	if _, err := NewPolar(1, math.Inf(1)); !errors.Is(err, ErrNonFinite) {
		t.Errorf("infinite angle err = %v, want ErrNonFinite", err)
	}
}

func TestPhasorTripletDecodeMissingPhase(t *testing.T) {
	data := []byte(`{"a":{"mag":1000,"ang_deg":0},"c":{"mag":1000,"ang_deg":120}}`)
	var triplet Triplet
	if err := json.Unmarshal(data, &triplet); err != nil {
		t.Fatalf("unmarshal unexpected error: %v", err)
	}
	if err := triplet.Validate(); !errors.Is(err, ErrMissingPhase) {
		t.Errorf("missing phase err = %v, want ErrMissingPhase", err)
	}
}

func TestPhasorDecodeRejectsMissingField(t *testing.T) {
	data := []byte(`{"a":{"ang_deg":0},"b":{"mag":1,"ang_deg":0},"c":{"mag":1,"ang_deg":0}}`)
	var triplet Triplet
	if err := json.Unmarshal(data, &triplet); !errors.Is(err, ErrMissingField) {
		t.Errorf("missing mag err = %v, want ErrMissingField", err)
	}
}

func TestPhasorDecodeRejectsNegativeMagnitude(t *testing.T) {
	data := []byte(`{"a":{"mag":-5,"ang_deg":0},"b":{"mag":1,"ang_deg":0},"c":{"mag":1,"ang_deg":0}}`)
	var triplet Triplet
	if err := json.Unmarshal(data, &triplet); !errors.Is(err, ErrNonPositiveMagnitude) {
		t.Errorf("negative mag err = %v, want ErrNonPositiveMagnitude", err)
	}
}

func TestPhasorDecodeAcceptsZeroMagnitude(t *testing.T) {
	data := []byte(`{"mag":0,"ang_deg":0}`)
	var p Phasor
	if err := json.Unmarshal(data, &p); err != nil {
		t.Fatalf("zero mag decode err = %v, want success", err)
	}
	if !p.IsZero(1e-12) {
		t.Errorf("decoded phasor = %v, want zero phasor", p)
	}
}
