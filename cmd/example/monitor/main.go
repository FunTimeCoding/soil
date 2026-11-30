package main

import (
	"github.com/funtimecoding/soil/pkg/bubbletea/model/monitor/fetch"
	"github.com/funtimecoding/soil/pkg/monitor/check/collect"
	monitorConstant "github.com/funtimecoding/soil/pkg/monitor/constant"
	"github.com/funtimecoding/soil/pkg/system/environment"
)

func main() {
	collectors := fetch.List(
		environment.Optional(monitorConstant.PluginEnvironment),
	)
	collect.LoopIndividual(collectors)

	if false {
		collect.Loop(collectors)
		collect.Check(false, false, collectors)
	}
}
