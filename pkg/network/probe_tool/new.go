package probe_tool

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/network/probe"
)

func New(
	p *probe.Probe,
	r face.Reporter,
) *Tool {
	return &Tool{probe: p, reporter: r}
}
