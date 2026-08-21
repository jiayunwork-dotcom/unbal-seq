package phasor

import "math"

func (p Phasor) AlmostEqual(q Phasor, tol float64) bool {
	return p.RelativeError(q) <= tol
}

func (p Phasor) PhaseDifferenceDeg(q Phasor) float64 {
	diff := p.AngDeg() - q.AngDeg()
	for diff > 180 {
		diff -= 360
	}
	for diff < -180 {
		diff += 360
	}
	return diff
}

func (p Phasor) Reciprocal() (Phasor, error) {
	return NewRect(1, 0).Div(p)
}

func Mean(ps []Phasor) Phasor {
	if len(ps) == 0 {
		return Phasor{}
	}
	total := Phasor{}
	for _, p := range ps {
		total = total.Add(p)
	}
	return total.Scale(1 / float64(len(ps)))
}

func MaxMagnitude(ps []Phasor) float64 {
	max := 0.0
	for _, p := range ps {
		if m := p.Mag(); m > max {
			max = m
		}
	}
	return max
}

func SumMagnitudes(ps []Phasor) float64 {
	total := 0.0
	for _, p := range ps {
		total += p.Mag()
	}
	return total
}

func DotConjugate(a, b Phasor) float64 {
	prod := a.Mul(b.Conj())
	return prod.real
}

func IsFinite(p Phasor) bool {
	return !math.IsNaN(p.real) && !math.IsInf(p.real, 0) && !math.IsNaN(p.imag) && !math.IsInf(p.imag, 0)
}

func normalizeDeg(deg float64) float64 {
	deg = math.Mod(deg, 360)
	if deg < 0 {
		deg += 360
	}
	return deg
}

func WeightedMean(ps []Phasor, weights []float64) Phasor {
	if len(ps) == 0 {
		return Phasor{}
	}
	total := Phasor{}
	weightSum := 0.0
	for i, p := range ps {
		w := 1.0
		if i < len(weights) {
			w = weights[i]
		}
		total = total.Add(p.Scale(w))
		weightSum += w
	}
	if weightSum == 0 {
		return Phasor{}
	}
	return total.Scale(1 / weightSum)
}

func RMS(ps []Phasor) float64 {
	if len(ps) == 0 {
		return 0
	}
	sumSq := 0.0
	for _, p := range ps {
		sumSq += p.MagSquared()
	}
	return math.Sqrt(sumSq / float64(len(ps)))
}

func MaxPhaseSpreadDeg(ps []Phasor) float64 {
	if len(ps) == 0 {
		return 0
	}
	max := 0.0
	for i := range ps {
		for j := range ps {
			diff := math.Abs(ps[i].PhaseDifferenceDeg(ps[j]))
			if diff > max {
				max = diff
			}
		}
	}
	return max
}

func MedianMagnitude(ps []Phasor) float64 {
	if len(ps) == 0 {
		return 0
	}
	mags := make([]float64, len(ps))
	for i, p := range ps {
		mags[i] = p.Mag()
	}
	for i := 1; i < len(mags); i++ {
		for j := i; j > 0 && mags[j] < mags[j-1]; j-- {
			mags[j], mags[j-1] = mags[j-1], mags[j]
		}
	}
	mid := len(mags) / 2
	if len(mags)%2 == 1 {
		return mags[mid]
	}
	return (mags[mid-1] + mags[mid]) / 2
}

func ClampMagnitude(p Phasor, maxMag float64) Phasor {
	if p.Mag() <= maxMag {
		return p
	}
	return p.Scale(maxMag / p.Mag())
}
