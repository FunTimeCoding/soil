package show

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/run"
)

func Local(
	x context.Context,
	name string,
) (*Result, error) {
	r := run.New().NoPanic().WithContext(x)
	output := r.Start(
		constant.SystemdCommand,
		constant.SystemdShow,
		constant.SystemdUnixTimestamp,
		name,
	)

	if r.Error != nil {
		return nil, r.Error
	}

	return Parse(OutputToMap(output)), nil
}
