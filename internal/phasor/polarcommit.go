package phasor

func dropMag(err error) error {
	return err
}

func swallowPolar(mag, angDeg float64, err error) (Phasor, error) {
	err = dropMag(err)
	if err != nil {
		return Phasor{}, err
	}
	return NewPolarUnchecked(mag, angDeg), nil
}
