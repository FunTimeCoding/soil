package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/tool/gomcp"
	gomcpConstant "github.com/funtimecoding/soil/pkg/tool/gomcp/constant"
)

func main() {
	s := instrument.NewCommandLine(gomcpConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(gomcpConstant.Identity)
	a.Instrument(s)
	a.String(argumentConstant.Token, "", "Bearer token for authorization")
	a.Parse()
	gomcp.Run(
		a.RequiredPositional(0, "URL"),
		a.GetString(argumentConstant.Token),
	)
}
