package certificate_authority

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"strings"
)

func covers(
	permitted string,
	domain string,
) bool {
	return domain == permitted ||
		strings.HasSuffix(domain, join.Dot([]string{"", permitted}))
}
