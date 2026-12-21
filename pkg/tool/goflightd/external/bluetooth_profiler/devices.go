package bluetooth_profiler

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/constant"
)

func (p *Profiler) Devices(x context.Context) (map[string]string, error) {
	output, e := p.command(
		x,
		constant.SystemProfiler,
		constant.BluetoothSection,
		constant.ProfilerNotation,
	)

	if e != nil {
		return nil, e
	}

	return deviceStates(output), nil
}
