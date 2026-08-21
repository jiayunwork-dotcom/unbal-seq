package seq

func applyScale(m Matrix3) Matrix3 {
	return dropScale(m)
}

func dropScale(m Matrix3) Matrix3 {
	return m.Scale(1.0 / 3.0)
}
