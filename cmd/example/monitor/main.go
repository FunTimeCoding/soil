package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/bubbletea/model/monitor/fetch"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/monitor/check/collect"
	monitorConstant "github.com/funtimecoding/soil/pkg/monitor/constant"
	"github.com/funtimecoding/soil/pkg/system/environment"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			collectors := fetch.List(
				environment.Optional(monitorConstant.PluginEnvironment),
			)
			collect.LoopIndividual(x, collectors)

			if false {
				collect.Loop(x, collectors)
				collect.Check(x, false, false, collectors)
			}
		},
	)
}
