package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/git"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gocrap"
	gocrapConstant "github.com/funtimecoding/soil/pkg/tool/gocrap/constant"
)

func main() {
	s := instrument.NewCommandLine(gocrapConstant.Identity)
	defer func() { s.Flush(recover()) }()
	root := git.FindDirectory()

	if root == "" {
		root = system.WorkDirectory()
	}

	o := gocrap.New(root, terminal.New(s))
	argument.CobraInstrument(o, s)
	argument.CobraStamp(o, gocrapConstant.Identity)
	argument.CobraExecute(o)
}
