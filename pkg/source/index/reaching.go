package index

import "slices"

func (s *Snapshot) reaching(
	path string,
	known map[string]bool,
) bool {
	if v, okay := known[path]; okay {
		return v
	}

	known[path] = false
	imports, found := s.imports(path)
	known[path] = !found || slices.ContainsFunc(
		imports,
		func(i string) bool { return s.reaching(i, known) },
	)

	return known[path]
}
