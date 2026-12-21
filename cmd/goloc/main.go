package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/measure"
	"github.com/funtimecoding/soil/pkg/measure/option"
	golocConstant "github.com/funtimecoding/soil/pkg/tool/goloc/constant"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, golocConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(golocConstant.Identity)
			a.Instrument(s)
			a.Boolean(argumentConstant.Notation, false, "JSON output")
			a.Boolean(
				argumentConstant.File,
				false,
				"One row per file instead of per language",
			)
			a.Boolean(
				argumentConstant.Verbose,
				false,
				"List files no language claimed",
			)
			a.String(
				argumentConstant.Skip,
				"",
				"Additional .gitignore lines to skip, comma separated",
			)
			a.String(
				argumentConstant.Language,
				"",
				"Only count these languages, comma separated",
			)
			a.Parse()
			o := option.New()
			o.Notation = a.GetBoolean(argumentConstant.Notation)
			o.FileBreakdown = a.GetBoolean(argumentConstant.File)
			o.Verbose = a.GetBoolean(argumentConstant.Verbose)
			o.Skips = a.Slice(argumentConstant.Skip)
			o.Languages = a.Slice(argumentConstant.Language)
			o.Paths = a.Positionals()

			if len(o.Paths) == 0 {
				o.Paths = []string{soil.CurrentDirectory}
			}

			measure.Run(o)
		},
	)
}
