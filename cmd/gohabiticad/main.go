package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	habiticaConstant "github.com/funtimecoding/soil/pkg/habitica/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/gohabiticad"
	gohabiticadConstant "github.com/funtimecoding/soil/pkg/tool/gohabiticad/constant"
	"github.com/funtimecoding/soil/pkg/tool/gohabiticad/option"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, gohabiticadConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gohabiticadConstant.Identity)
			a.Web()
			a.Metric()
			a.Parse()
			o := option.New()
			o.Metric.Address = a.MetricAddress()
			o.Read(a)
			o.Host = environment.Required(habiticaConstant.HostEnvironment)
			gohabiticad.Run(x, o, s)
		},
	)
}
