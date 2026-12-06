package dictionary

import (
	soilStrings "github.com/funtimecoding/soil/pkg/strings"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"strings"
)

func ScanContent(
	raw string,
	w map[string]*WordUsage,
) {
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
