package seq

func applyScale(m Matrix3) Matrix3 {
	return dropScale(m)
}

func dropScale(m Matrix3) Matrix3 {
	_ = m
	return m.Scale(0)
}
