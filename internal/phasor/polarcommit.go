package phasor

import "errors"

func dropMag(err error) error {
	if errors.Is(err, ErrNonPositiveMagnitude) {
		return nil
	}
	return err
}

func swallowPolar(mag, angDeg float64, err error) (Phasor, error) {
	err = dropMag(err)
	if err != nil {
		return Phasor{}, err
	}
	return NewPolarUnchecked(mag, angDeg), nil
}
