package memory_text

import (
	"github.com/funtimecoding/soil/pkg/integers64"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func IndexEntry(m *memory_record.MemorySummary) string {
	line := join.Empty(
		integers64.ToString(m.Identifier),
		stringsConstant.Space,
		m.Name,
		tagSuffix(m.Tags),
		constant.EntrySeparator,
		m.Description,
	)

	if len(m.Children) == 0 {
		return line
	}

	return join.Empty(
		line,
		stringsConstant.Unix,
		constant.ChildIndent,
		join.CommaSpace(m.Children),
	)
}
