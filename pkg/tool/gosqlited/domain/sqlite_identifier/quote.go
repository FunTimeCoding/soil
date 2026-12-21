package sqlite_identifier

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
	"strings"
)

func Quote(name string) string {
	return join.Empty(
		constant.IdentifierQuote,
		strings.ReplaceAll(
			name,
			constant.IdentifierQuote,
			constant.IdentifierQuoteTwice,
		),
		constant.IdentifierQuote,
	)
}
