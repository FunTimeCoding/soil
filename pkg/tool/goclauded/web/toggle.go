package web

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (s *Server) toggle(
	x context.Context,
	identifier string,
	name string,
	lit bool,
) error {
	if name != constant.CruiseToggle {
		_, e := s.label.Light(x, identifier, name, lit)

		return e
	}

	if lit {
		return s.cruise.Set(x, identifier, constant.CruiseEnabled)
	}

	return s.cruise.Set(x, identifier, constant.CruiseDisabled)
}
