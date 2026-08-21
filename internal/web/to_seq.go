package web

import (
	"net/http"

	"unbal-seq/internal/phasor"
	"unbal-seq/internal/seq"
)

type toSeqRequest struct {
	Mode   string         `json:"mode"`
	Phases phasor.Triplet `json:"phases"`
}

type toSeqResponse struct {
	Mode        string            `json:"mode"`
	Seq         seq.Set           `json:"seq"`
	Balance     seq.Metrics       `json:"balance"`
	Composition seq.Composition   `json:"composition"`
	Phases      phasor.TripletDTO `json:"phases"`
}

func (s *Server) handleToSeq(w http.ResponseWriter, r *http.Request) {
	if !requirePost(w, r) {
		return
	}
	var req toSeqRequest
	if err := decodeBody(r, &req); err != nil {
		badRequest(w, err)
		return
	}
	mode, err := seq.ParseMode(req.Mode)
	if err != nil {
		badRequest(w, err)
		return
	}
	phaseSet, err := mode.ValidateTriplet(req.Phases)
	if err != nil {
		badRequest(w, err)
		return
	}
	seqSet := seq.ToSequence(phaseSet)
	writeJSON(w, http.StatusOK, toSeqResponse{
		Mode:        mode.String(),
		Seq:         seqSet,
		Balance:     seq.BalanceMetrics(seqSet, seq.DefaultTolerance),
		Composition: seq.DecomposeShare(phaseSet),
		Phases:      req.Phases.DTO(),
	})
}
