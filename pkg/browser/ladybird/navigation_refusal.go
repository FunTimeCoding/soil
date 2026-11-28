package ladybird

import (
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
)

func navigationRefusal(locator string) func(string, string) error {
	return func(
		code string,
		text string,
	) error {
		if code == constant.LadybirdUnknownError &&
			text == constant.LadybirdNavigationFailed {
			return not_found.Format("page not loaded: %s", locator)
		}

		return refusal(code, text)
	}
}
