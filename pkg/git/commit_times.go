package git

import (
	"context"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/funtimecoding/soil/pkg/strings/split"
	"github.com/funtimecoding/soil/pkg/system/run"
	"strconv"
	"time"
)

func CommitTimes(x context.Context, directory string) (map[string]time.Time, error) {
	r := run.New().NoPanic()
	r.Directory = directory
	r.Start(
		x,
		constant.Command,
		constant.Log,
		constant.CommitTimeFormat,
		constant.NameOnly,
		constant.Relative,
		constant.Pathspec,
		soil.CurrentDirectory,
	)

	if r.Error != nil {
		return nil, r.Error
	}

	result := make(map[string]time.Time)
	var current time.Time

	for _, line := range split.NewLine(r.OutputString) {
		if line == "" {
			continue
		}

		if n, e := strconv.ParseInt(line, 10, 64); e == nil {
			current = time.Unix(n, 0)

			continue
		}

		if _, okay := result[line]; !okay {
			result[line] = current
		}
	}

	return result, nil
}
