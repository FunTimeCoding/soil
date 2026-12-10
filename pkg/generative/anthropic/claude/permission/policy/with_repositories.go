package policy

func (w *Walk) WithRepositories(paths ...string) *Walk {
	for _, p := range paths {
		if settled, okay := settle(p); okay {
			w.repositories = append(w.repositories, settled)
		}
	}

	return w
}
