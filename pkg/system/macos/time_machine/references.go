package time_machine

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"regexp"
	"time"
)

func (c *Client) References(x context.Context) ([]time.Time, error) {
	output, e := start(
		x,
		constant.Defaults,
		constant.DefaultsRead,
		constant.TimeMachineSettings,
	)

	if e != nil {
		return nil, fmt.Errorf("read backup settings: %w", e)
	}

	var result []time.Time

	for _, m := range regexp.MustCompile(constant.SnapshotReferencePattern).
		FindAllStringSubmatch(output, -1) {
		reference, f := time.Parse(constant.SnapshotReferenceLayout, m[1])

		if f != nil {
			return nil, fmt.Errorf("parse snapshot reference: %w", f)
		}

		result = append(result, reference)
	}

	return result, nil
}
