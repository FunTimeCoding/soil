package scan

import "io/fs"

func (s *Service) checkSharedError(
	v fs.FS,
	path string,
) {
	if c := unsharedErrorConcern(v, path); c != nil {
		s.Concerns = append(s.Concerns, c)
	}
}
