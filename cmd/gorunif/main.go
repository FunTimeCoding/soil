package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	gitConstant "github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system"
	gorunifConstant "github.com/funtimecoding/soil/pkg/tool/gorunif/constant"
	"github.com/funtimecoding/soil/pkg/tool/gorunif/run_if"
	"github.com/funtimecoding/soil/pkg/tool/gorunif/run_if/option"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, gorunifConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gorunifConstant.Identity)
			a.Instrument(s)
			a.String(
				argumentConstant.Base,
				"",
				"Base commit (default: remote tracking branch)",
			)
			a.String(
				argumentConstant.Head,
				gitConstant.HeadReference,
				"Head commit",
			)
			a.Boolean(
				gorunifConstant.Suffix,
				false,
				"Match path as suffix instead of prefix",
			)
			a.Boolean(argumentConstant.Verbose, false, "Verbose output")
			a.Parse()
			o := option.New()
			o.Directory = system.WorkDirectory()
			o.Verbose = a.GetBoolean(argumentConstant.Verbose)
			o.Base = a.GetString(argumentConstant.Base)
			o.Head = a.GetString(argumentConstant.Head)
			o.Suffix = a.GetBoolean(gorunifConstant.Suffix)
			o.Pattern = a.RequiredPositional(0, "PATTERN")
			o.Execute = a.RequiredPositional(1, "EXECUTE")
			run_if.Run(x, o)
		},
	)
}
