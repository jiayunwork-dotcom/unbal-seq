package phasor

import "math"

func AddVectors(a, b [3]Phasor) [3]Phasor {
	return [3]Phasor{a[0].Add(b[0]), a[1].Add(b[1]), a[2].Add(b[2])}
}

func SubVectors(a, b [3]Phasor) [3]Phasor {
	return [3]Phasor{a[0].Sub(b[0]), a[1].Sub(b[1]), a[2].Sub(b[2])}
}

func ScaleVector(v [3]Phasor, k float64) [3]Phasor {
	return [3]Phasor{v[0].Scale(k), v[1].Scale(k), v[2].Scale(k)}
}

func VectorSum(v [3]Phasor) Phasor {
	return Sum(v[0], v[1], v[2])
}

func VectorMaxMagnitude(v [3]Phasor) float64 {
	return MaxMagnitude(v[:])
}

func VectorRMS(v [3]Phasor) float64 {
	return RMS(v[:])
}

func VectorNorm(v [3]Phasor) float64 {
	return math.Sqrt(v[0].MagSquared() + v[1].MagSquared() + v[2].MagSquared())
}

func VectorRelativeError(a, b [3]Phasor) float64 {
	ref := VectorNorm(a)
	if ref == 0 {
		ref = VectorNorm(b)
	}
	if ref == 0 {
		return 0
	}
	return VectorNorm(SubVectors(a, b)) / ref
}

func VectorIsZero(v [3]Phasor, tol float64) bool {
	return v[0].IsZero(tol) && v[1].IsZero(tol) && v[2].IsZero(tol)
}

func VectorMagnitudes(v [3]Phasor) (float64, float64, float64) {
	return v[0].Mag(), v[1].Mag(), v[2].Mag()
}

func VectorAngles(v [3]Phasor) (float64, float64, float64) {
	return v[0].AngDeg(), v[1].AngDeg(), v[2].AngDeg()
}

func VectorApply(v [3]Phasor, fn func(Phasor) Phasor) [3]Phasor {
	return [3]Phasor{fn(v[0]), fn(v[1]), fn(v[2])}
}
