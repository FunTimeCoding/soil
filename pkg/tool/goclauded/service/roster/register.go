package roster

import "github.com/funtimecoding/soil/pkg/tool/goclauded/store/ensure_result"

func (s *Service) Register(sessionIdentifier string) (*ensure_result.Result, error) {
	return s.RegisterReserved(sessionIdentifier, "")
}
