package time_machine

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"regexp"
	"time"
)

func (c *Client) Snapshots(x context.Context) ([]time.Time, error) {
	output, e := start(
		x,
		constant.TimeMachine,
		constant.TimeMachineSnapshotList,
		"/",
	)

	if e != nil {
		return nil, fmt.Errorf("list local snapshots: %w", e)
	}

	var result []time.Time

	for _, name := range regexp.MustCompile(constant.SnapshotPattern).
		FindAllString(output, -1) {
		snapshot, f := time.ParseInLocation(
			constant.SnapshotLayout,
			name,
			time.Local,
		)

		if f != nil {
			return nil, fmt.Errorf("parse local snapshot: %w", f)
		}

		result = append(result, snapshot)
	}

	return result, nil
}
