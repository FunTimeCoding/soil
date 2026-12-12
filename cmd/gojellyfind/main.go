package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/tool/gojellyfind"
	gojellyfindConstant "github.com/funtimecoding/soil/pkg/tool/gojellyfind/constant"
	"github.com/funtimecoding/soil/pkg/tool/gojellyfind/option"
)

func main() {
	s := instrument.New(gojellyfindConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(gojellyfindConstant.Identity)
	a.Web()
	a.Metric()
	a.Parse()
	o := option.New()
	o.Metric.Address = a.MetricAddress()
	o.Read(a)
	gojellyfind.Run(o, s)
}
