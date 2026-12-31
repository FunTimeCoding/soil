package time_machine

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"regexp"
)

func (c *Client) BackupActive(x context.Context) (bool, error) {
	output, e := start(x, constant.TimeMachine, constant.TimeMachineStatus)

	if e != nil {
		return false, fmt.Errorf("read backup status: %w", e)
	}

	match := regexp.MustCompile(constant.BackupActivePattern).
		FindStringSubmatch(output)

	if match == nil {
		return false, unexpected.Format("backup status: %q", output)
	}

	return match[1] == constant.TimeMachineActive, nil
}
