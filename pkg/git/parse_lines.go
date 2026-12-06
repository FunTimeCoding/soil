package git

import (
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/go-git/go-git/v5/plumbing/format/gitignore"
	"strings"
)

func ParseLines(lines []string) []gitignore.Pattern {
	return ParsePatterns([]byte(strings.Join(lines, stringsConstant.Unix)), nil)
}
