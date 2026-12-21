package memory_text

import (
	"github.com/funtimecoding/soil/pkg/floats"
	"github.com/funtimecoding/soil/pkg/integers64"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func RelevantMemory(r *memory_record.SearchResult) string {
	return join.Empty(
		constant.MemoryHeadingPrefix,
		r.Name,
		constant.IdentifierOpen,
		integers64.ToString(r.Identifier),
		constant.IdentifierClose,
		tagSuffix(r.Tags),
		constant.RankSeparator,
		floats.ToStringRounded(r.Rank),
		stringsConstant.Unix,
		baseLine(r.Metadata),
		r.Content,
		stringsConstant.Unix,
	)
}
