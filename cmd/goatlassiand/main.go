package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	atlassianConstant "github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand"
	goatlassiandConstant "github.com/funtimecoding/soil/pkg/tool/goatlassiand/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/option"
)

func main() {
	s := instrument.New(goatlassiandConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(goatlassiandConstant.Identity)
	a.Web()
	a.Metric()
	a.Parse()
	o := option.New()
	o.Metric.Address = a.MetricAddress()
	o.Read(a)
	o.Project = environment.Slice(
		atlassianConstant.JiraDefaultProjectKeyEnvironment,
	)
	goatlassiand.Run(o, s)
}
