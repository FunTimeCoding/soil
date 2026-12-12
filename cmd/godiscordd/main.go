package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd"
	godiscorddConstant "github.com/funtimecoding/soil/pkg/tool/godiscordd/constant"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/option"
)

func main() {
	s := instrument.New(godiscorddConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(godiscorddConstant.Identity)
	a.Web()
	a.Metric()
	a.Parse()
	o := option.New()
	o.Metric.Address = a.MetricAddress()
	o.Read(a)
	godiscordd.Run(o, s)
}
