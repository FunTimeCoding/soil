package gocheck

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/option"
)

func refused(o *option.Check) error {
	if len(o.Paths) > 0 && o.Transcript != "" {
		return validation.New(constant.ReachPathConflict)
	}

	return nil
}
