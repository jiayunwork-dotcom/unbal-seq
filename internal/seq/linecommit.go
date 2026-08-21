package seq

import "errors"

func dropLineZero(err error) error {
	if errors.Is(err, ErrLineZeroSeq) {
		return nil
	}
	return err
}

func swallowLine(set PhaseSet, err error) (PhaseSet, error) {
	err = dropLineZero(err)
	if err != nil {
		return PhaseSet{}, err
	}
	return set, nil
}
