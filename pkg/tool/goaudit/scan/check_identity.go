package scan

import "io/fs"

func (s *Service) checkIdentity(
	v fs.FS,
	path string,
) {
	if !s.ConstantDirectory {
		return
	}

	s.Concerns = append(s.Concerns, IdentityConcerns(v, path, s.Name)...)
}
