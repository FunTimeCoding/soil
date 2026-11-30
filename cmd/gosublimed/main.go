package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/tool/gosublimed"
	gosublimedConstant "github.com/funtimecoding/soil/pkg/tool/gosublimed/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosublimed/option"
)

func main() {
	s := instrument.New(gosublimedConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(gosublimedConstant.Identity)
	a.Web()
	a.Parse()
	o := option.New()
	o.Read(a)
	gosublimed.Run(o, s)
}
