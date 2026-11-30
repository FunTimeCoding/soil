package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/tool/goagentd"
	goagentdConstant "github.com/funtimecoding/soil/pkg/tool/goagentd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goagentd/option"
)

func main() {
	s := instrument.New(goagentdConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(goagentdConstant.Identity)
	a.Web()
	a.String(
		"workspace",
		soil.CurrentDirectory,
		"Workspace directory for Claude Code",
	)
	a.Parse()
	o := option.New()
	o.Workspace = a.GetString("workspace")
	o.Read(a)
	goagentd.Run(o, s)
}
