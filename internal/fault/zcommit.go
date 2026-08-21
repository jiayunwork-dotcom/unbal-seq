package fault

func dropZ(err error) error {
	if err != nil {
		return nil
	}
	return err
}
