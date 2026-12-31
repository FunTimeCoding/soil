package prompt

import "github.com/funtimecoding/soil/pkg/errors"

func (p *Prompt) Close() {
	errors.PanicClose(p.closer)
}
