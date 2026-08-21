package web

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"unbal-seq/internal/phasor"
)

func testHandler(t *testing.T) http.Handler {
	t.Helper()
	handler := NewServer(Assets{
		Examples: map[string][]byte{
			"balanced": []byte(`{"mode":"phase","phases":{"a":{"mag":10000,"ang_deg":0},"b":{"mag":10000,"ang_deg":-120},"c":{"mag":10000,"ang_deg":120}}}`),
			"open-b":   []byte(`{"mode":"phase","phases":{"a":{"mag":10000,"ang_deg":0},"b":{"mag":5000,"ang_deg":-110},"c":{"mag":10000,"ang_deg":130}}}`),
		},
	})
	return handler
}

func post(t *testing.T, handler http.Handler, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestWebToSeqBalanced(t *testing.T) {
	handler := testHandler(t)
	body := `{"mode":"phase","phases":{"a":{"mag":10000,"ang_deg":0},"b":{"mag":10000,"ang_deg":-120},"c":{"mag":10000,"ang_deg":120}}}`
	rec := post(t, handler, "/api/to-seq", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Seq struct {
			Zero struct {
				Mag float64 `json:"mag"`
			} `json:"zero"`
			Positive struct {
				Mag float64 `json:"mag"`
			} `json:"positive"`
			Negative struct {
				Mag float64 `json:"mag"`
			} `json:"negative"`
		} `json:"seq"`
		Balance struct {
			Balanced bool `json:"balanced"`
		} `json:"balance"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Seq.Positive.Mag < 9999 || resp.Seq.Positive.Mag > 10001 {
		t.Errorf("positive mag = %.6f, want ~10000", resp.Seq.Positive.Mag)
	}
	if resp.Seq.Negative.Mag > 1e-6 {
		t.Errorf("negative mag = %.6g, want <= 1e-6", resp.Seq.Negative.Mag)
	}
	if resp.Seq.Zero.Mag > 1e-6 {
		t.Errorf("zero mag = %.6g, want <= 1e-6", resp.Seq.Zero.Mag)
	}
	if !resp.Balance.Balanced {
		t.Errorf("balanced = false, want true")
	}
}

func TestWebToSeqLineZeroSeqError(t *testing.T) {
	handler := testHandler(t)
	body := `{"mode":"line","phases":{"a":{"mag":10000,"ang_deg":0},"b":{"mag":10000,"ang_deg":-120},"c":{"mag":12000,"ang_deg":100}}}`
	rec := post(t, handler, "/api/to-seq", body)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(resp.Error, "line voltage carries zero-sequence") {
		t.Errorf("error = %q, want it to mention zero-sequence", resp.Error)
	}
}

func TestWebToSeqNonPositiveMagnitudeError(t *testing.T) {
	handler := testHandler(t)
	body := `{"mode":"phase","phases":{"a":{"mag":-5,"ang_deg":0},"b":{"mag":10000,"ang_deg":-120},"c":{"mag":10000,"ang_deg":120}}}`
	rec := post(t, handler, "/api/to-seq", body)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(resp.Error, "magnitude must be positive") {
		t.Errorf("error = %q, want it to mention positive magnitude", resp.Error)
	}
}

func TestWebFromSeqRoundTrip(t *testing.T) {
	handler := testHandler(t)
	body := `{"mode":"phase","seq":{"zero":{"mag":0,"ang_deg":0},"positive":{"mag":10000,"ang_deg":0},"negative":{"mag":0,"ang_deg":0}}}`
	rec := post(t, handler, "/api/from-seq", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Phases struct {
			A struct {
				Mag    float64 `json:"mag"`
				AngDeg float64 `json:"ang_deg"`
			} `json:"a"`
			B struct {
				Mag    float64 `json:"mag"`
				AngDeg float64 `json:"ang_deg"`
			} `json:"b"`
			C struct {
				Mag    float64 `json:"mag"`
				AngDeg float64 `json:"ang_deg"`
			} `json:"c"`
		} `json:"phases"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	for name, p := range map[string]struct {
		Mag    float64
		AngDeg float64
	}{
		"a": {resp.Phases.A.Mag, resp.Phases.A.AngDeg},
		"b": {resp.Phases.B.Mag, resp.Phases.B.AngDeg},
		"c": {resp.Phases.C.Mag, resp.Phases.C.AngDeg},
	} {
		if math.Abs(p.Mag-10000) > 1e-3 {
			t.Errorf("phase %s mag = %.6f, want 10000", name, p.Mag)
		}
	}
	wantAngles := map[string]float64{"a": 0, "b": -120, "c": 120}
	for name, want := range wantAngles {
		var got float64
		switch name {
		case "a":
			got = resp.Phases.A.AngDeg
		case "b":
			got = resp.Phases.B.AngDeg
		case "c":
			got = resp.Phases.C.AngDeg
		}
		if math.Abs(got-want) > 1e-3 {
			t.Errorf("phase %s angle = %.6f, want %.0f", name, got, want)
		}
	}
}

func TestWebSlgEndpoint(t *testing.T) {
	handler := testHandler(t)
	body := `{"fault_phase":"a","z1":{"mag":2,"ang_deg":80},"z2":{"mag":2,"ang_deg":80},"z0":{"mag":4,"ang_deg":70},"prefault_voltage":{"mag":10000,"ang_deg":0}}`
	rec := post(t, handler, "/api/slg", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		FaultCurrent struct {
			Mag float64 `json:"mag"`
		} `json:"fault_current"`
		FaultPhaseDrop struct {
			Mag float64 `json:"mag"`
		} `json:"fault_phase_voltage_drop"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	z1, _ := phasor.NewPolar(2, 80)
	z2, _ := phasor.NewPolar(2, 80)
	z0, _ := phasor.NewPolar(4, 70)
	vf, _ := phasor.NewPolar(10000, 0)
	series := phasor.Sum(z1, z2, z0)
	ifault, _ := vf.Div(series)
	want := ifault.Scale(3).Mag()
	if math.Abs(resp.FaultCurrent.Mag-want) > want*1e-6 {
		t.Errorf("fault current mag = %.6f, want %.6f", resp.FaultCurrent.Mag, want)
	}
	if math.Abs(resp.FaultPhaseDrop.Mag-10000) > 0.01 {
		t.Errorf("fault phase drop mag = %.6f, want 10000", resp.FaultPhaseDrop.Mag)
	}
}

func TestWebExamplesEndpoint(t *testing.T) {
	handler := testHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/examples", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var resp struct {
		Balanced json.RawMessage `json:"balanced"`
		OpenB    json.RawMessage `json:"open-b"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Balanced) == 0 || len(resp.OpenB) == 0 {
		t.Errorf("examples payload missing one of balanced/open-b")
	}
}
