package cruise

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"time"
)

func ParseGrace(text string) (*time.Duration, error) {
	switch text {
	case constant.CruiseEnabled:
		return new(constant.CruiseGrace), nil
	case constant.CruiseDisabled:
		return new(time.Duration(0)), nil
	}

	return nil, validation.New("cruise is on or off, not %q", text)
}
