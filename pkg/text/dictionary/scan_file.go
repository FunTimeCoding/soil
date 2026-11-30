package dictionary

import (
	soilStrings "github.com/funtimecoding/soil/pkg/strings"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/system"
	"strings"
)

func ScanFile(
	base string,
	name string,
	w map[string]*WordUsage,
) {
	raw := system.MustReadFile(base, name)
	token := map[string]bool{}
	tokenize(strings.ToLower(raw), token)
	tokenize(
		strings.ToLower(
			splitDigit(
				strings.ReplaceAll(
					soilStrings.SplitCase(raw),
					"_",
					stringsConstant.Space,
				),
			),
		),
		token,
	)

	for _, u := range w {
		if !u.Used && token[u.lower] {
			u.Used = true
		}
	}
}
