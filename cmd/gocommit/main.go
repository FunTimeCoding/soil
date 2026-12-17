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
	"github.com/funtimecoding/soil/pkg/tool/gocommit/commit"
	"github.com/funtimecoding/soil/pkg/tool/gocommit/commit/option"
	gocommitConstant "github.com/funtimecoding/soil/pkg/tool/gocommit/constant"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, gocommitConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gocommitConstant.Identity)
			a.Instrument(s)
			common.Arguments(a)
			a.String(
				argumentConstant.Branch,
				gitConstant.MainBranch,
				"Branch to commit to",
			)
			a.String(argumentConstant.Path, "", "Path in repository")
			a.String(argumentConstant.Template, "", "Template file for commit")
			var replaces []string
			a.StringSliceVariable(
				&replaces,
				argumentConstant.Replace,
				nil,
				"One or more key-value pairs to replace (Example: FOO=BAR)",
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
			o.Template = a.GetString(argumentConstant.Template)
			o.Replace = replaces
			o.Message = a.RequiredPositional(0, "MESSAGE")

			if e := commit.Run(x, o); e != nil {
				terminal.New(s).Exitf("%s\n", e)
			}
		},
	)
}
