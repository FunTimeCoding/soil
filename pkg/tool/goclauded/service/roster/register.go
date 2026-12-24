package roster

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/ensure_result"
)

func (s *Service) Register(x context.Context, sessionIdentifier string) (*ensure_result.Result, error) {
	return s.RegisterReserved(x, sessionIdentifier, "")
}
