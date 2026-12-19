package outdated

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system/macos/brew"
	"github.com/funtimecoding/soil/pkg/system/macos/brew/formula"
)

func collect(x context.Context) []*formula.Formula {
	c := brew.New()
	r := c.Outdated(x)
	var result []*formula.Formula

	for _, e := range r.Formulae {
		result = append(result, formula.New(e))
	}

	return result
}
