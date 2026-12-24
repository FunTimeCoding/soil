package action

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"maragu.dev/gomponents/html"
)

func (a *Action) Hidden(
	name string,
	value string,
) *Action {
	a.fields = append(
		a.fields,
		html.Input(
			html.Type(constant.HiddenInputType),
			html.Name(name),
			html.Value(value),
		),
	)

	return a
}
