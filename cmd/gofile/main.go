package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/monitor/check/file"
	"github.com/funtimecoding/soil/pkg/monitor/check/file/option"
	monitorConstant "github.com/funtimecoding/soil/pkg/monitor/constant"
	"github.com/funtimecoding/soil/pkg/strings/split"
	"github.com/funtimecoding/soil/pkg/system/environment"
	gofileConstant "github.com/funtimecoding/soil/pkg/tool/gofile/constant"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, gofileConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gofileConstant.Identity)
			a.Instrument(s)
			a.Boolean(argumentConstant.Notation, false, "JSON output")
			a.Boolean(argumentConstant.All, false, "Include filtered in output")
			a.Boolean(argumentConstant.Verbose, false, "Verbose output")
			a.Parse()
			o := option.New()
			o.Notation = a.GetBoolean(argumentConstant.Notation)
			o.All = a.GetBoolean(argumentConstant.All)
			o.Verbose = a.GetBoolean(argumentConstant.Verbose)
			o.Paths = a.Positionals()

			if v := environment.Optional(monitorConstant.PathEnvironment); v != "" {
				o.Paths = append(o.Paths, split.Comma(v)...)
			}

			file.Check(o)
		},
	)
}
