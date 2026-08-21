package web

import (
	"net/http"

	"unbal-seq/internal/phasor"
	"unbal-seq/internal/seq"
)

type fromSeqRequest struct {
	Mode string  `json:"mode"`
	Seq  seq.Set `json:"seq"`
}

type fromSeqResponse struct {
	Mode   string            `json:"mode"`
	Phases phasor.TripletDTO `json:"phases"`
	Seq    seq.Set           `json:"seq"`
}

func (s *Server) handleFromSeq(w http.ResponseWriter, r *http.Request) {
	if !requirePost(w, r) {
		return
	}
	var req fromSeqRequest
	if err := decodeBody(r, &req); err != nil {
		badRequest(w, err)
		return
	}
	mode, err := seq.ParseMode(req.Mode)
	if err != nil {
		badRequest(w, err)
		return
	}
	if err := mode.ValidateSequence(req.Seq); err != nil {
		badRequest(w, err)
		return
	}
	phaseSet := seq.SequenceToPhase(req.Seq)
	writeJSON(w, http.StatusOK, fromSeqResponse{
		Mode:   mode.String(),
		Phases: phasor.NewTriplet(phaseSet.A, phaseSet.B, phaseSet.C).DTO(),
		Seq:    req.Seq,
	})
}
