package probe_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/network/constant"
	"github.com/funtimecoding/soil/pkg/network/probe"
	"github.com/funtimecoding/soil/pkg/network/probe_tool"
)

func (o *Tester) Tool() *probe_tool.Tool {
	o.t.Helper()

	return probe_tool.New(probe.New(constant.ProbeTimeout), memory.New())
}
