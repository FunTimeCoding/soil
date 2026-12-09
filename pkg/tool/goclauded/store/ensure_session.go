package store

import "github.com/funtimecoding/soil/pkg/tool/goclauded/store/ensure_result"

func (s *Store) EnsureSession(identifier string) (*ensure_result.Result, error) {
	return s.EnsureReservedSession(identifier, "")
}
