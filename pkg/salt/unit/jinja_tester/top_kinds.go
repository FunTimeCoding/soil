package jinja_tester

func (s *Tester) TopKinds(name string) []string {
	s.t.Helper()
	result := []string{}

	for _, n := range s.Template(name).Body {
		result = append(result, kindName(n.Kind))
	}

	return result
}
