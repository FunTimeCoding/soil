package label

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (s *Service) SwapLabel(
	x context.Context,
	sessionIdentifier string,
	name string,
	key string,
	expect string,
	value string,
) (string, error) {
	if r := allowRefusal(key, value); r != nil {
		return "", r
	}

	old, e := s.store.GetLabel(x, sessionIdentifier, key)

	if e != nil {
		return "", e
	}

	applied, f := s.store.SwapLabel(x, sessionIdentifier, key, expect, value)

	if f != nil {
		return "", f
	}

	if !applied && expect == "" {
		return "", conflict.Format(constant.LabelHeld, key)
	}

	if !applied {
		return "", conflict.Format(constant.LabelNotHeld, key, expect)
	}

	return s.record(x, sessionIdentifier, name, "", key, old)
}
