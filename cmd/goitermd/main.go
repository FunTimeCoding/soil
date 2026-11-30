package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/tool/goitermd"
	goitermdConstant "github.com/funtimecoding/soil/pkg/tool/goitermd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goitermd/option"
)

func main() {
	s := instrument.New(goitermdConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(goitermdConstant.Identity)
	a.Web()
	a.Parse()
	o := option.New()
	o.Read(a)
	goitermd.Run(o, s)
}
