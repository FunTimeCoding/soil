package web

import "github.com/funtimecoding/soil/pkg/tool/goclauded/constant"

func (s *Server) toggle(
	identifier string,
	name string,
	lit bool,
) error {
	if name != constant.CruiseToggle {
		_, e := s.label.Light(identifier, name, lit)

		return e
	}

	if lit {
		return s.cruise.Set(identifier, constant.CruiseEnabled)
	}

	return s.cruise.Set(identifier, constant.CruiseDisabled)
}
