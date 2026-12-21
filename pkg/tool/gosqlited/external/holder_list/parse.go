package holder_list

import (
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/types/holder"
	"strconv"
	"strings"
)

func parse(
	output string,
	own int,
) []*holder.Holder {
	result := []*holder.Holder{}
	var current *holder.Holder

	for line := range strings.SplitSeq(output, "\n") {
		if line == "" {
			continue
		}

		switch line[0] {
		case constant.HolderProcessField:
			process, e := strconv.Atoi(line[1:])
			current = nil

			if e == nil && process != own {
				current = holder.New(process, "")
				result = append(result, current)
			}
		case constant.HolderCommandField:
			if current != nil {
				current.Command = line[1:]
			}
		}
	}

	return result
}
