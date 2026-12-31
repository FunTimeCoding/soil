package base

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func Envelope(
	service string,
	items ...string,
) string {
	return join.NewLine(
		append(
			append([]string{"{}"}, items...),
			`{"type":"event"}`,
			fmt.Sprintf(
				`{"release":"%s@v1","exception":[{"type":"alfaError","value":"one"}]}`,
				service,
			),
		),
	)
}
