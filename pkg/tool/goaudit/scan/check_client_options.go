package scan

import "io/fs"

func (s *Service) checkClientOptions(
	v fs.FS,
	path string,
) {
	if c := closedClientOptionsConcern(v, path); c != nil {
		s.Concerns = append(s.Concerns, c)
	}
}
