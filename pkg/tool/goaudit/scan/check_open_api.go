package scan

import "io/fs"

func (s *Service) checkOpenAPI(
	v fs.FS,
	path string,
) {
	c := openAPIConcern(v, path, s.Name)

	if c != nil {
		s.Concerns = append(s.Concerns, c)
	}
}
