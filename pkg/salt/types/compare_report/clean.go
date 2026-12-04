package compare_report

func (r *Report) clean() bool {
	unchanged := len(r.NewMissing) == 0 &&
		len(r.NewUnreached) == 0 &&
		len(r.NewUnreachedFiles) == 0 &&
		len(r.NewDanglingStates) == 0 &&
		len(r.NewDanglingFiles) == 0 &&
		len(r.NewDanglingRequisites) == 0 &&
		len(r.NewUnparsed) == 0

	if len(r.Facts) > 0 {
		return unchanged &&
			len(r.RenderLost) == 0 &&
			len(r.RenderGained) == 0 &&
			len(r.NewFails) == 0
	}

	return unchanged && len(r.LostReached) == 0 && len(r.LostPossible) == 0
}
