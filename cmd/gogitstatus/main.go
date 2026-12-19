package main

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/git/check/status"
	"github.com/funtimecoding/soil/pkg/git/check/status/option"
	gitConstant "github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	monitorConstant "github.com/funtimecoding/soil/pkg/monitor/constant"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/environment"
	gogitstatusConstant "github.com/funtimecoding/soil/pkg/tool/gogitstatus/constant"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, gogitstatusConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gogitstatusConstant.Identity)
			a.Instrument(s)
			a.Boolean(argumentConstant.Notation, false, "JSON output")
			a.Boolean(argumentConstant.All, false, "Include filtered in output")
			a.Boolean(argumentConstant.Verbose, false, "Verbose output")
			a.String(
				argumentConstant.Path,
				"",
				"Path to scan for git repositories. If not set, the current work directory will be used.",
			)
			a.Integer(
				argumentConstant.Depth,
				3,
				fmt.Sprintf(
					"Depth to scan for %s. Default is 3.",
					monitorConstant.GoGitStatus.Plural,
				),
			)
			a.Parse()
			o := option.New()
			o.Notation = a.GetBoolean(argumentConstant.Notation)
			o.All = a.GetBoolean(argumentConstant.All)
			o.Verbose = a.GetBoolean(argumentConstant.Verbose)
			o.Path = a.GetString(argumentConstant.Path)
			o.Depth = a.GetInteger(argumentConstant.Depth)
			o.Exclude = environment.Slice(
				gitConstant.RepositoryExcludeEnvironment,
			)

			if s := environment.Optional(gitConstant.RepositoryRootEnvironment); s != "" {
				o.Path = s
			}

			if o.Path == "" {
				o.Path = system.WorkDirectory()
			}

			status.Check(x, o)
		},
	)
}
