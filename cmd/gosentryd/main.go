package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	errorsConstant "github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/gosentryd"
	gosentrydConstant "github.com/funtimecoding/soil/pkg/tool/gosentryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosentryd/option"
)

func main() {
	s := instrument.New(gosentrydConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(gosentrydConstant.Identity)
	a.Web()
	a.Metric()
	a.Parse()
	o := option.New()
	o.Metric.Address = a.MetricAddress()
	o.Read(a)
	o.Organization = environment.Required(
		errorsConstant.OrganizationEnvironment,
	)
	o.Host = environment.Required(errorsConstant.HostEnvironment)
	gosentryd.Run(o, s)
}
