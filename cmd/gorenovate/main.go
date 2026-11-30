package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/kubernetes/client"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gorenovate"
	gorenovateConstant "github.com/funtimecoding/soil/pkg/tool/gorenovate/constant"
)

func main() {
	s := instrument.NewCommandLine(gorenovateConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(gorenovateConstant.Identity)
	a.Instrument(s)
	a.Parse()
	found := gorenovate.Run(client.NewEnvironment(), system.WorkDirectory())

	if found {
		terminal.New(s).Exit(1)
	}
}
