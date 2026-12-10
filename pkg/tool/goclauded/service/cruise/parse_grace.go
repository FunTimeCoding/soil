package cruise

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/refusal"
	"time"
)

func ParseGrace(text string) (*time.Duration, error) {
	switch text {
	case constant.CruiseOn:
		return new(constant.CruiseGrace), nil
	case constant.CruiseOff:
		return new(time.Duration(0)), nil
	}

	return nil, refusal.New(fmt.Sprintf("cruise is on or off, not %q", text))
}
