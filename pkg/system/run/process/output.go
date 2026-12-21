package process

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"io"
	"strings"
)

func (p *Process) Output() string {
	if p.stdout == nil {
		return ""
	}

	b, e := io.ReadAll(p.stdout)
	errors.Panic(e)

	return strings.TrimSpace(string(b))
}
