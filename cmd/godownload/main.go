package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/common"
	godownloadConstant "github.com/funtimecoding/soil/pkg/tool/godownload/constant"
	"github.com/funtimecoding/soil/pkg/tool/godownload/download"
	"github.com/funtimecoding/soil/pkg/tool/godownload/download/option"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, godownloadConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(godownloadConstant.Identity)
			a.Instrument(s)
			common.Arguments(a)
			a.String(
				argumentConstant.PackageVersion,
				soil.LatestVersion,
				"Version to download, falls back to latest if not found",
			)
			a.String(
				argumentConstant.Output,
				environment.Fallback("OUTPUT", godownloadConstant.DefaultOutput),
				"Output directory for executable",
			)
			a.Boolean(argumentConstant.Verbose, false, "Verbose output")
			a.Parse()
			common.ValidateArguments(a)
			o := option.New()
			o.Host = a.GetString(argumentConstant.Host)
			o.Token = a.GetString(argumentConstant.Token)
			o.Owner = a.GetString(argumentConstant.Owner)
			o.Repository = a.GetString(argumentConstant.Repository)
			o.PackageVersion = a.GetString(argumentConstant.PackageVersion)
			o.Output = a.GetString(argumentConstant.Output)
			o.Verbose = a.GetBoolean(argumentConstant.Verbose)
			o.Package = a.RequiredPositional(0, "PACKAGE")
			o.Directory = system.WorkDirectory()

			if e := download.Run(x, o); e != nil {
				terminal.New(s).Exitf("%s\n", e)
			}
		},
	)
}
