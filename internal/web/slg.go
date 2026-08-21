package web

import (
	"net/http"

	"unbal-seq/internal/fault"
	"unbal-seq/internal/phasor"
)

type slgRequest struct {
	FaultPhase      string     `json:"fault_phase"`
	Z1              phasor.DTO `json:"z1"`
	Z2              phasor.DTO `json:"z2"`
	Z0              phasor.DTO `json:"z0"`
	PrefaultVoltage phasor.DTO `json:"prefault_voltage"`
}

type slgResponse struct {
	FaultPhase            string                 `json:"fault_phase"`
	SequenceCurrents      fault.SequenceCurrents `json:"sequence_currents"`
	FaultCurrent          phasor.DTO             `json:"fault_current"`
	FaultPhaseDrop        phasor.DTO             `json:"fault_phase_voltage_drop"`
	PostfaultVoltages     [3]phasor.DTO          `json:"postfault_voltages"`
	PostfaultLineVoltages [3]phasor.DTO          `json:"postfault_line_voltages"`
	PostfaultSeqVoltages  fault.SequenceCurrents `json:"postfault_sequence_voltages"`
	PrefaultVoltage       phasor.DTO             `json:"prefault_voltage"`
}

func (s *Server) handleSlg(w http.ResponseWriter, r *http.Request) {
	if !requirePost(w, r) {
		return
	}
	var req slgRequest
	if err := decodeBody(r, &req); err != nil {
		badRequest(w, err)
		return
	}
	phase, err := fault.ParseFaultPhase(req.FaultPhase)
	if err != nil {
		badRequest(w, err)
		return
	}
	z1, err := req.Z1.Phasor()
	if err != nil {
		badRequest(w, err)
		return
	}
	z2, err := req.Z2.Phasor()
	if err != nil {
		badRequest(w, err)
		return
	}
	z0, err := req.Z0.Phasor()
	if err != nil {
		badRequest(w, err)
		return
	}
	vf, err := req.PrefaultVoltage.Phasor()
	if err != nil {
		badRequest(w, err)
		return
	}
	result, err := fault.Solve(fault.Input{
		FaultPhase:      phase,
		Z1:              z1,
		Z2:              z2,
		Z0:              z0,
		PrefaultVoltage: vf,
	})
	if err != nil {
		badRequest(w, err)
		return
	}
	post := result.Postfault.PhaseVoltages
	postLine := result.PostfaultLineVoltages()
	writeJSON(w, http.StatusOK, slgResponse{
		FaultPhase:            phase.String(),
		SequenceCurrents:      result.SequenceCurrent,
		FaultCurrent:          phasor.DTOFromPhasor(result.FaultCurrent),
		FaultPhaseDrop:        phasor.DTOFromPhasor(result.FaultPhaseDrop),
		PostfaultVoltages:     phasor.DTOsFromPhasors(post),
		PostfaultLineVoltages: phasor.DTOsFromPhasors(postLine),
		PostfaultSeqVoltages:  result.Postfault.SequenceVoltages,
		PrefaultVoltage:       req.PrefaultVoltage,
	})
}
