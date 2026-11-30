package gocheck

import (
	"github.com/funtimecoding/soil/pkg/source/build_tag"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/option"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/types/check_result"
)

func Check(o *option.Check) (*check_result.Result, error) {
	r, delegated, e := Delegate(o)

	if e != nil || delegated {
		return r, e
	}

	build_tag.Memoize()

	return Run(o)
}
