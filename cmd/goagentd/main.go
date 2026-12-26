package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/tool/goagentd"
	goagentdConstant "github.com/funtimecoding/soil/pkg/tool/goagentd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goagentd/option"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, goagentdConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(goagentdConstant.Identity)
			a.Web()
			a.OptionalMetric()
			a.String(
				"workspace",
				soil.CurrentDirectory,
				"Workspace directory for Claude Code",
			)
			a.Parse()
			o := option.New()
			o.Workspace = a.GetString("workspace")
			o.Read(a)
			o.Metric.Address = a.MetricAddress()
			goagentd.Run(x, o, s)
		},
	)
}
