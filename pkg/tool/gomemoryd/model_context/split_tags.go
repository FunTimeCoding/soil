package model_context

import (
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"strings"
)

func splitTags(raw string) ([]string, bool) {
	var result []string
	stripped := false

	for one := range strings.SplitSeq(raw, stringsConstant.Comma) {
		clean := strings.Trim(one, constant.TagCutset)

		if clean != strings.TrimSpace(one) {
			stripped = true
		}

		if clean != "" {
			result = append(result, clean)
		}
	}

	return result, stripped
}
