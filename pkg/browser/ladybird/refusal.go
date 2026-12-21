package ladybird

import (
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/errors/validation"
)

func refusal(
	code string,
	text string,
) error {
	switch code {
	case constant.LadybirdNoSuchNode,
		constant.LadybirdNoSuchFrame,
		constant.LadybirdNoSuchWindow:

		return not_found.Format("%s: %s", code, text)
	case constant.LadybirdInvalidArgument:
		return validation.New("%s: %s", code, text)
	}

	if code == constant.LadybirdUnknownError && text == constant.LadybirdConnectionLost {
		return unavailable.Format("browser %s: %s", code, text)
	}

	return unexpected.Format("browser %s: %s", code, text)
}
