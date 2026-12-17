package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goyaml"
	goyamlConstant "github.com/funtimecoding/soil/pkg/tool/goyaml/constant"
	"strings"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, goyamlConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(goyamlConstant.Identity)
			a.Instrument(s)
			a.Parse()
			t := terminal.New(s)

			if a.ArgumentCount() == 0 {
				t.Exitf("%s\n", goyamlConstant.Identity.Usage())
			}

			if v := goyaml.Run(a.Positionals()); len(v) > 0 {
				t.Exitf("%s\n", strings.Join(v, "\n"))
			}
		},
	)
}
