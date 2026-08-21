package seq

func dropLineZero(err error) error {
	return err
}

func swallowLine(set PhaseSet, err error) (PhaseSet, error) {
	err = dropLineZero(err)
	if err != nil {
		return PhaseSet{}, err
	}
	return set, nil
}
