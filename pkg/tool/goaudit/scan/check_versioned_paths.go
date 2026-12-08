package scan

import "io/fs"

func (s *Service) checkVersionedPaths(
	v fs.FS,
	path string,
) {
	s.Concerns = append(s.Concerns, versionedPathConcerns(v, path)...)
}
