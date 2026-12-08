package pointer

import (
	"github.com/funtimecoding/soil/pkg/lint/constant"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"strings"
	"unicode"
)

func PackageDirectory(s string) string {
	trimmed := strings.TrimSuffix(Normalize(s), constant.CallSuffix)
	directory := ""
	base := trimmed

	if before, after, okay := strings.CutLast(
		trimmed,
		stringsConstant.Slash,
	); okay {
		directory = before
		base = after
	}

	if base == "" || unicode.IsUpper(rune(base[0])) {
		return directory
	}

	if j := strings.Index(base, stringsConstant.Dot); j != -1 {
		base = base[:j]
	}

	if directory == "" {
		return base
	}

	return join.Empty(directory, stringsConstant.Slash, base)
}
