package gobreak

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/text/literal_edit/block"
	"github.com/funtimecoding/soil/pkg/tool/gobreak/break_file"
	"github.com/funtimecoding/soil/pkg/tool/gobreak/constant"
)

func fileBlocks(
	b *break_file.Break,
	file string,
) ([]*block.Block, string) {
	var result []*block.Block

	for _, d := range b.Edits {
		if d.File != file {
			continue
		}

		k := block.NewSearch(len(result)+1, d.Find, d.Replace)

		if e := k.Validate(); e != nil {
			return nil, e.Error()
		}

		if d.Find == d.Replace {
			return nil, fmt.Sprintf(constant.UnchangedEdit, len(result)+1)
		}

		result = append(result, k)
	}

	return result, ""
}
