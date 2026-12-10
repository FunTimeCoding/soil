package policy

func (w *Walk) WithConfiguration(variables ...string) *Walk {
	w.configuration = append(w.configuration, variables...)

	return w
}
