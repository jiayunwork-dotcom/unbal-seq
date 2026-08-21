package phasor

import (
	"math"
	"math/cmplx"
)

type Phasor struct {
	real float64
	imag float64
}

func NewRect(real, imag float64) Phasor {
	return Phasor{real: real, imag: imag}
}

func NewPolar(mag, angDeg float64) (Phasor, error) {
	if err := ValidatePolar(mag, angDeg); err != nil {
		return swallowPolar(mag, angDeg, err)
	}
	return NewPolarUnchecked(mag, angDeg), nil
}

func NewPolarUnchecked(mag, angDeg float64) Phasor {
	rad := angDeg * math.Pi / 180
	return Phasor{
		real: mag * math.Cos(rad),
		imag: mag * math.Sin(rad),
	}
}

func FromComplex(c complex128) Phasor {
	return Phasor{real: real(c), imag: imag(c)}
}

func (p Phasor) Real() float64 {
	return p.real
}

func (p Phasor) Imag() float64 {
	return p.imag
}

func (p Phasor) Complex() complex128 {
	return complex(p.real, p.imag)
}

func (p Phasor) Mag() float64 {
	return math.Hypot(p.real, p.imag)
}

func (p Phasor) AngRad() float64 {
	return math.Atan2(p.imag, p.real)
}

func (p Phasor) AngDeg() float64 {
	return p.AngRad() * 180 / math.Pi
}

func (p Phasor) MagSquared() float64 {
	return p.real*p.real + p.imag*p.imag
}

func (p Phasor) IsZero(tol float64) bool {
	return p.MagSquared() <= tol*tol
}

func (p Phasor) Add(q Phasor) Phasor {
	return Phasor{real: p.real + q.real, imag: p.imag + q.imag}
}

func (p Phasor) Sub(q Phasor) Phasor {
	return Phasor{real: p.real - q.real, imag: p.imag - q.imag}
}

func (p Phasor) Scale(s float64) Phasor {
	return Phasor{real: p.real * s, imag: p.imag * s}
}

func (p Phasor) Mul(q Phasor) Phasor {
	return Phasor{
		real: p.real*q.real - p.imag*q.imag,
		imag: p.real*q.imag + p.imag*q.real,
	}
}

func (p Phasor) Div(q Phasor) (Phasor, error) {
	d := q.MagSquared()
	if d == 0 {
		return Phasor{}, ErrDivisionByZero
	}
	return Phasor{
		real: (p.real*q.real + p.imag*q.imag) / d,
		imag: (p.imag*q.real - p.real*q.imag) / d,
	}, nil
}

func (p Phasor) Conj() Phasor {
	return Phasor{real: p.real, imag: -p.imag}
}

func (p Phasor) Neg() Phasor {
	return Phasor{real: -p.real, imag: -p.imag}
}

func (p Phasor) Rotate(angDeg float64) Phasor {
	return p.Mul(NewPolarUnchecked(1, angDeg))
}

func (p Phasor) ScaleRotate(s, angDeg float64) Phasor {
	return p.Mul(NewPolarUnchecked(s, angDeg))
}

func Sum(ps ...Phasor) Phasor {
	total := Phasor{}
	for _, p := range ps {
		total = total.Add(p)
	}
	return total
}

func (p Phasor) RelativeError(q Phasor) float64 {
	ref := math.Max(p.Mag(), q.Mag())
	if ref == 0 {
		return math.Max(math.Abs(p.real), math.Abs(p.imag))
	}
	return p.Sub(q).Mag() / ref
}

func (p Phasor) Unit() Phasor {
	mag := p.Mag()
	if mag == 0 {
		return Phasor{}
	}
	return Phasor{real: p.real / mag, imag: p.imag / mag}
}

func (p Phasor) Sqrt() Phasor {
	return FromComplex(cmplx.Sqrt(p.Complex()))
}

func (p Phasor) Pow(n float64) Phasor {
	mag := p.Mag()
	if mag == 0 {
		return Phasor{}
	}
	return NewPolarUnchecked(math.Pow(mag, n), p.AngDeg()*n)
}

func (p Phasor) Ln() Phasor {
	return Phasor{
		real: math.Log(p.Mag()),
		imag: p.AngRad(),
	}
}

func (p Phasor) Exp() Phasor {
	return FromComplex(cmplx.Exp(p.Complex()))
}

func (p Phasor) NormalizedAngleDeg() float64 {
	deg := math.Mod(p.AngDeg(), 360)
	if deg < 0 {
		deg += 360
	}
	return deg
}

func (p Phasor) LeadingPhaseDeg(q Phasor) float64 {
	return normalizeDeg(p.AngDeg() - q.AngDeg())
}

func (p Phasor) Distance(q Phasor) float64 {
	return p.Sub(q).Mag()
}

func (p Phasor) Midpoint(q Phasor) Phasor {
	return Phasor{real: (p.real + q.real) / 2, imag: (p.imag + q.imag) / 2}
}
