package jinja_tester

func (s *Tester) Outline(name string) []string {
	s.t.Helper()

	return outlineLines(s.Template(name).Body, "")
}
