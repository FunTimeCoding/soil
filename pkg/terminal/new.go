package terminal

import (
	"github.com/funtimecoding/soil/pkg/face"
	"os"
)

func New(
	e face.CommandEnder,
	o ...Option,
) *Terminal {
	result := &Terminal{
		ender:   e,
		output:  os.Stdout,
		failure: os.Stderr,
		exit:    os.Exit,
	}

	for _, p := range o {
		p(result)
	}

	return result
}
