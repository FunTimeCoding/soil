package gomonitor

import (
	"github.com/funtimecoding/soil/pkg/bubbletea"
	"github.com/funtimecoding/soil/pkg/bubbletea/model/monitor"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/monitor/check/collect"
	"github.com/funtimecoding/soil/pkg/tool/gomonitor/option"
	gomonitordFace "github.com/funtimecoding/soil/pkg/tool/gomonitord/face"
)

func Run(
	o *option.Monitor,
	r face.Reporter,
) {
	if o.Once {
		collect.Check(o.DryRun, o.Parallel, o.Collectors)

		return
	}

	var c gomonitordFace.Client

	if o.Connect && o.Monitor != nil {
		c = o.Monitor()
	}

	m := monitor.New(o.Connect, o.Auto, c, o.Collectors, o.User, o.Hostname, r)
	defer m.Close()
	bubbletea.RunLogged(m, o.LogPath)
}
