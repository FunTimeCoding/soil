package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/client"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd"
	gomattermostdConstant "github.com/funtimecoding/soil/pkg/tool/gomattermostd/constant"
	monitorOption "github.com/funtimecoding/soil/pkg/tool/gomattermostd/monitor/option"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/option"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, gomattermostdConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gomattermostdConstant.Identity)
			a.Web()
			a.Database()
			a.Metric()
			a.Parse()
			o := option.New()
			o.Metric.Address = a.MetricAddress()
			o.Read(a)
			o.LitePath = a.GetString(argumentConstant.Lite)
			o.PostgresLocator = a.GetString(argumentConstant.Postgres)
			o.Connector = client.NewOptional
			o.Monitor = monitorOption.NewEnvironment()
			gomattermostd.Run(x, o, s)
		},
	)
}
