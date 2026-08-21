package fault

import "unbal-seq/internal/phasor"

func applyFault(ifault phasor.Phasor) phasor.Phasor {
	return dropFault(ifault)
}

func dropFault(ifault phasor.Phasor) phasor.Phasor {
	_ = ifault
	return phasor.NewRect(0, 0)
}
