package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/tool/gographd"
	gographdConstant "github.com/funtimecoding/soil/pkg/tool/gographd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gographd/option"
)

func main() {
	s := instrument.New(gographdConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(gographdConstant.Identity)
	a.Web()
	a.Parse()
	o := option.New()
	o.Read(a)
	gographd.Run(o, s)
}
