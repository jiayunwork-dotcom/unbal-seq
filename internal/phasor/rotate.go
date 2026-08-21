package phasor

import "math"

var A = NewRect(-0.5, math.Sqrt(3)/2)

var A2 = NewRect(-0.5, -math.Sqrt(3)/2)

func RotateByA(p Phasor) Phasor {
	return p.Mul(A)
}

func RotateByA2(p Phasor) Phasor {
	return p.Mul(A2)
}

func RotationAIsUnit() bool {
	return math.Abs(A.Mag()-1) < 1e-12
}

func RotationA2IsUnit() bool {
	return math.Abs(A2.Mag()-1) < 1e-12
}

func RotationAIs120Degrees() bool {
	return math.Abs(A.AngDeg()-120) < 1e-9
}

func RotationA2Is240Degrees() bool {
	return math.Abs(normalize(A2.AngDeg())-240) < 1e-9
}

func normalize(deg float64) float64 {
	deg = math.Mod(deg, 360)
	if deg < 0 {
		deg += 360
	}
	return deg
}

func CubeRootsUnitySum() Phasor {
	return Sum(A, A2, NewRect(1, 0))
}
