package prompt

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (p *Prompt) Line(
	format string,
	a ...any,
) {
	_, e := fmt.Fprintln(p.output, fmt.Sprintf(format, a...))
	errors.Panic(e)
}
