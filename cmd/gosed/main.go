package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	gitConstant "github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/common"
	gosedConstant "github.com/funtimecoding/soil/pkg/tool/gosed/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosed/sed"
	"github.com/funtimecoding/soil/pkg/tool/gosed/sed/option"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, gosedConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gosedConstant.Identity)
			a.Instrument(s)
			common.Arguments(a)
			a.String(
				argumentConstant.Branch,
				gitConstant.MainBranch,
				"Branch to commit to",
			)
			a.String(argumentConstant.Path, "", "Path in repository")
			var replaces []string
			a.StringSliceVariable(
				&replaces,
				argumentConstant.Replace,
				nil,
				"One or more prefix replaces (Example: 'image: app:=v1.2.3')",
			)
			var actions []string
			a.StringSliceVariable(
				&actions,
				argumentConstant.Action,
				nil,
				"One or more file:prefix=value actions for multi-file commits",
			)
			a.Parse()
			common.ValidateArguments(a)
			o := option.New()
			o.Host = a.GetString(argumentConstant.Host)
			o.Token = a.GetString(argumentConstant.Token)
			o.Owner = a.GetString(argumentConstant.Owner)
			o.Repository = a.GetString(argumentConstant.Repository)
			o.Branch = a.GetString(argumentConstant.Branch)
			o.Path = a.GetString(argumentConstant.Path)
			o.Replaces = sed.Parse(replaces)
			o.RawActions = actions
			o.Message = a.RequiredPositional(0, "MESSAGE")

			if e := sed.Run(x, o); e != nil {
				terminal.New(s).Exitf("%s\n", e)
			}
		},
	)
}
