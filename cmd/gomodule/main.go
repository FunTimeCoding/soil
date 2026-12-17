package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	gitConstant "github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/funtimecoding/soil/pkg/go_mod/check/version/option"
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/strings/split"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gomodule"
	gomoduleConstant "github.com/funtimecoding/soil/pkg/tool/gomodule/constant"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewOptionalCommandLine(x, gomoduleConstant.Identity)
			defer func() { s.Flush(recover()) }()
			directory := system.WorkDirectory()
			v := option.New()
			v.Path = environment.Fallback(
				gitConstant.RepositoryRootEnvironment,
				directory,
			)

			if k := environment.Optional(goModConstant.VersionSkipEnvironment); k != "" {
				v.Skip = split.Comma(k)
			}

			o := gomodule.New(directory, v, terminal.New(s))
			argument.CobraInstrument(o, s)
			argument.CobraStamp(o, gomoduleConstant.Identity)
			argument.CobraExecute(x, o)
		},
	)
}
