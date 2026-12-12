package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/client"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd"
	gomattermostdConstant "github.com/funtimecoding/soil/pkg/tool/gomattermostd/constant"
	monitorOption "github.com/funtimecoding/soil/pkg/tool/gomattermostd/monitor/option"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/option"
)

func main() {
	s := instrument.New(gomattermostdConstant.Identity)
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
	gomattermostd.Run(o, s)
}
