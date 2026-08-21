package seq

import (
	"unbal-seq/internal/phasor"
)

type Matrix3 struct {
	Entries [3][3]phasor.Phasor
}

func Identity() Matrix3 {
	m := Matrix3{}
	for i := range m.Entries {
		for j := range m.Entries[i] {
			if i == j {
				m.Entries[i][j] = phasor.NewRect(1, 0)
			}
		}
	}
	return m
}

func Zero() Matrix3 {
	return Matrix3{}
}

func (m Matrix3) Scale(k float64) Matrix3 {
	out := Matrix3{}
	for i := range m.Entries {
		for j := range m.Entries[i] {
			out.Entries[i][j] = m.Entries[i][j].Scale(k)
		}
	}
	return out
}

func (m Matrix3) MulVec(v [3]phasor.Phasor) [3]phasor.Phasor {
	var out [3]phasor.Phasor
	for i := range m.Entries {
		out[i] = phasor.Sum(
			m.Entries[i][0].Mul(v[0]),
			m.Entries[i][1].Mul(v[1]),
			m.Entries[i][2].Mul(v[2]),
		)
	}
	return out
}

func (m Matrix3) Row(i int) [3]phasor.Phasor {
	return m.Entries[i]
}

func (m Matrix3) Col(j int) [3]phasor.Phasor {
	return [3]phasor.Phasor{m.Entries[0][j], m.Entries[1][j], m.Entries[2][j]}
}

func (m Matrix3) Transpose() Matrix3 {
	out := Matrix3{}
	for i := range m.Entries {
		for j := range m.Entries[i] {
			out.Entries[j][i] = m.Entries[i][j]
		}
	}
	return out
}

func MatrixProduct(a, b Matrix3) Matrix3 {
	out := Matrix3{}
	for i := range out.Entries {
		for j := range out.Entries[i] {
			out.Entries[i][j] = phasor.Sum(
				a.Entries[i][0].Mul(b.Entries[0][j]),
				a.Entries[i][1].Mul(b.Entries[1][j]),
				a.Entries[i][2].Mul(b.Entries[2][j]),
			)
		}
	}
	return out
}

func FortescueTransform() Matrix3 {
	a := phasor.A
	a2 := phasor.A2
	m := Matrix3{
		Entries: [3][3]phasor.Phasor{
			{phasor.NewRect(1, 0), phasor.NewRect(1, 0), phasor.NewRect(1, 0)},
			{phasor.NewRect(1, 0), a, a2},
			{phasor.NewRect(1, 0), a2, a},
		},
	}
	return m.Scale(1.0 / 3.0)
}

func FortescueInverse() Matrix3 {
	a := phasor.A
	a2 := phasor.A2
	return Matrix3{
		Entries: [3][3]phasor.Phasor{
			{phasor.NewRect(1, 0), phasor.NewRect(1, 0), phasor.NewRect(1, 0)},
			{phasor.NewRect(1, 0), a2, a},
			{phasor.NewRect(1, 0), a, a2},
		},
	}
}

func TransformProductIsIdentity() bool {
	prod := MatrixProduct(FortescueTransform(), FortescueInverse())
	id := Identity()
	for i := range prod.Entries {
		for j := range prod.Entries[i] {
			if !prod.Entries[i][j].AlmostEqual(id.Entries[i][j], 1e-12) {
				return false
			}
		}
	}
	return true
}
