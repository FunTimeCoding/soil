package gocheck

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/option"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/types/check_result"
)

func Check(x context.Context, o *option.Check) (*check_result.Result, error) {
	if f := refused(o); f != nil {
		return nil, f
	}

	r, delegated, e := Delegate(x, o)

	if e != nil || delegated {
		return r, e
	}

	return Run(x, o)
}
