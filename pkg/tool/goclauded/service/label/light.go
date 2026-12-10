package label

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/refusal"
	"slices"
)

func (s *Service) Light(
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
			sessionIdentifier,
			constant.AllowLabel,
			toggle,
		)
	} else {
		old, e = s.store.RemoveLabel(
			sessionIdentifier,
			constant.AllowLabel,
			toggle,
		)
	}

	if e != nil {
		return "", e
	}

	return s.record(
		sessionIdentifier,
		constant.WebActor,
		"",
		constant.AllowLabel,
		old,
	)
}
