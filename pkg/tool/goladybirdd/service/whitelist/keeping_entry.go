package whitelist

import (
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/model/whitelist_entry"
	"strings"
)

func keepingEntry(
	entries []*whitelist_entry.Entry,
	domain string,
) string {
	for _, v := range entries {
		if domain == v.Domain ||
			strings.HasSuffix(domain, join.Empty(stringsConstant.Dot, v.Domain)) {
			return v.Domain
		}
	}

	return ""
}
