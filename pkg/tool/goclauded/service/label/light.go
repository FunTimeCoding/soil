package label

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/refusal"
	"slices"
)

func (s *Service) Light(
	x context.Context,
	sessionIdentifier string,
	toggle string,
	lit bool,
) (string, error) {
	if !slices.Contains(constant.AllowToggles, toggle) {
		return "", refusal.New(fmt.Sprintf("no toggle %q", toggle))
	}

	var old []string
	var e error

	if lit {
		old, e = s.store.AddLabel(
			x,
			sessionIdentifier,
			constant.AllowLabel,
			toggle,
		)
	} else {
		old, e = s.store.RemoveLabel(
			x,
			sessionIdentifier,
			constant.AllowLabel,
			toggle,
		)
	}

	if e != nil {
		return "", e
	}

	return s.record(
		x,
		sessionIdentifier,
		constant.WebActor,
		"",
		constant.AllowLabel,
		old,
	)
}
