package changed

import (
	"context"
	"github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/funtimecoding/soil/pkg/strings/slice"
	"github.com/funtimecoding/soil/pkg/strings/split"
	"strings"
)

func NewPushReferences(
	x context.Context,
	directory string,
	input string,
) *Range {
	lines := slice.StripEmpty(split.NewLine(strings.TrimSpace(input)))

	if len(lines) == 0 {
		return NewPush(x, directory)
	}

	for _, line := range lines {
		fields := strings.Fields(line)

		if len(fields) < 4 {
			continue
		}

		local, remote := fields[1], fields[3]

		if local == constant.ZeroHash {
			continue
		}

		if remote == constant.ZeroHash {
			return NewPush(x, directory)
		}

		return New(remote, local)
	}

	return NewNone()
}
