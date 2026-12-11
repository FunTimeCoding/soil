package selector

func (s *Selector) Admits(labels map[string]string) bool {
	for _, m := range s.Matchers {
		value, okay := labels[m.Name]

		if okay && !m.Admits(value) {
			return false
		}
	}

	return true
}
