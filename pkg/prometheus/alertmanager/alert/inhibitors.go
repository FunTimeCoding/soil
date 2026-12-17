package alert

func (a *Alert) Inhibitors() []string {
	if a.Raw == nil || a.Raw.Status == nil {
		return nil
	}

	return a.Raw.Status.InhibitedBy
}
