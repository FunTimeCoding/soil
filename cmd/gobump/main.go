package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gobump"
	gobumpConstant "github.com/funtimecoding/soil/pkg/tool/gobump/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobump/option"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, gobumpConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gobumpConstant.Identity)
			a.Instrument(s)
			a.Parse()
			o := option.New()
			o.Increase = a.RequiredPositional(0, "INCREASE")
			o.Directory = system.WorkDirectory()

			if e := gobump.Run(x, o); e != nil {
				terminal.New(s).Exitf("%s\n", e)
			}
		},
	)
}
