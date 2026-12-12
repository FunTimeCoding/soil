package alert

func (a *Alert) SilencedBy() []string {
	if a.Raw == nil || a.Raw.Status == nil {
		return nil
	}

	return a.Raw.Status.SilencedBy
}
