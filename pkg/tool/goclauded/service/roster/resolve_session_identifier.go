package roster

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/resolve_result"
)

func (s *Service) ResolveSessionIdentifier(x context.Context, query string) (*resolve_result.Result, error) {
	return s.store.ResolveSessionIdentifier(x, query)
}
