package apply_runner

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/types/host_command"
	"strings"
)

func (r *Runner) hostPattern(
	x context.Context,
	d *host_command.HostCommand,
	host string,
	directory string,
	inventoryDirectory string,
) (string, error) {
	if host == "" {
		return d.Group, nil
	}

	pattern := fmt.Sprintf(constant.HostCommandPattern, d.Group, host)
	list := r.newRun().NoPanic()
	list.Directory = directory
	list.Start(
		x,
		adHoc(inventoryDirectory, pattern, constant.ListHostsFlag)...)

	if list.Error != nil {
		return "", fmt.Errorf(
			constant.ListHostsFailed,
			list.Error,
			strings.TrimSpace(list.ErrorString),
		)
	}

	if !listed(list.OutputString, host) {
		return "", validation.New(constant.HostCommandForeign, host, d.Group)
	}

	return pattern, nil
}
