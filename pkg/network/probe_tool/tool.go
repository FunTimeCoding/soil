package probe_tool

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/network/probe"
)

type Tool struct {
	probe    *probe.Probe
	reporter face.Reporter
}
