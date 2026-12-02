package compare_report

func (r *Report) clean() bool {
	return len(r.LostReached) == 0 &&
		len(r.LostPossible) == 0 &&
		len(r.NewMissing) == 0 &&
		len(r.NewUnreached) == 0 &&
		len(r.NewUnreachedFiles) == 0 &&
		len(r.NewDanglingStates) == 0 &&
		len(r.NewDanglingFiles) == 0
}
