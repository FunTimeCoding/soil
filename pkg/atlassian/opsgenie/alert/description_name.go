package alert

func (a *Alert) descriptionName(s string) string {
	if a.nameAlias != nil {
		return a.nameAlias(s)
	}

	return s
}
