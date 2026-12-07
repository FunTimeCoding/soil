package gocheck

import (
	"github.com/funtimecoding/soil/pkg/tool/goanalyze/configuration"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/option"
)

func commentSetting(o *option.Check) bool {
	return o.Comment || configuration.Load(o.Root).Comment
}
