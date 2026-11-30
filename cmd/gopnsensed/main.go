package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed"
	gopnsensedConstant "github.com/funtimecoding/soil/pkg/tool/gopnsensed/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/option"
)

func main() {
	s := instrument.New(gopnsensedConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(gopnsensedConstant.Identity)
	a.Web()
	a.Parse()
	o := option.New()
	o.Read(a)
	gopnsensed.Run(o, s)
}
