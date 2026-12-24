package flag

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/flag"
)

func (s *Service) Flags(x context.Context, includeMitigated bool) ([]flag.Flag, error) {
	return s.store.List(x, includeMitigated)
}
