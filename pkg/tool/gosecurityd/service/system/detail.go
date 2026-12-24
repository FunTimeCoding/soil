package system

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/system_result"
)

func (s *Service) Detail(x context.Context, name string) (*system_result.Detail, error) {
	v, e := s.store.System(x, name)

	if e != nil {
		return nil, e
	}

	return s.assess(x, v)
}
