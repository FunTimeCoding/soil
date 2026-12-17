package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/terminal"
	gowaitConstant "github.com/funtimecoding/soil/pkg/tool/gowait/constant"
	"github.com/funtimecoding/soil/pkg/tool/gowait/wait"
	"github.com/funtimecoding/soil/pkg/tool/gowait/wait/option"
	"time"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, gowaitConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gowaitConstant.Identity)
			a.Instrument(s)
			a.String(argumentConstant.File, "", "File to wait for")
			a.String(argumentConstant.Process, "", "Process to wait for")
			a.String(argumentConstant.Locator, "", "Locator to wait for")
			a.String(argumentConstant.Contains, "", "String for locator")
			a.Duration(argumentConstant.Timeout, 3*time.Minute, "")
			a.Boolean(argumentConstant.Verbose, false, "Verbose output")
			a.Parse()
			o := option.New()
			o.File = a.GetString(argumentConstant.File)
			o.Process = a.GetString(argumentConstant.Process)
			o.Locator = a.GetString(argumentConstant.Locator)
			o.Contains = a.GetString(argumentConstant.Contains)
			o.Timeout = a.GetDuration(argumentConstant.Timeout)
			o.Verbose = a.GetBoolean(argumentConstant.Verbose)

			if e := wait.Run(x, o); e != nil {
				terminal.New(s).Exitf("%s\n", e)
			}
		},
	)
}
