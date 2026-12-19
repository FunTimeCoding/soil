package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system/macos/check/brew/outdated"
	"github.com/funtimecoding/soil/pkg/system/macos/check/brew/outdated/option"
	gobrewConstant "github.com/funtimecoding/soil/pkg/tool/gobrew/constant"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, gobrewConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gobrewConstant.Identity)
			a.Instrument(s)
			a.Boolean(
				argumentConstant.Copyable,
				false,
				"Disable OSC8 links and add a copyable link instead",
			)
			a.Boolean(argumentConstant.Notation, false, "JSON output")
			a.Boolean(argumentConstant.All, false, "Include filtered in output")
			a.Parse()
			o := option.New()
			o.Copyable = a.GetBoolean(argumentConstant.Copyable)
			o.Notation = a.GetBoolean(argumentConstant.Notation)
			o.All = a.GetBoolean(argumentConstant.All)
			outdated.Check(x, o)
		},
	)
}
