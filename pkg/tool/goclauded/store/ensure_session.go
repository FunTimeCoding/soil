package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/ensure_result"
)

func (s *Store) EnsureSession(x context.Context, identifier string) (*ensure_result.Result, error) {
	return s.EnsureReservedSession(x, identifier, "")
}
