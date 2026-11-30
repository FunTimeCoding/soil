package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/gobuild"
	gobuildConstant "github.com/funtimecoding/soil/pkg/tool/gobuild/constant"
)

func main() {
	r := reporter.NewOptional(gobuildConstant.Identity.Name()).Start()
	defer func() { r.RecoverFlush(recover()) }()
	o := gobuild.New(system.WorkDirectory(), system.Home())
	argument.CobraStamp(o, gobuildConstant.Identity)
	argument.CobraExecute(o)
}
