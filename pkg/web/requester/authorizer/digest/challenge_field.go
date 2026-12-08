package digest

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"strings"
)

func challengeField(
	challenge string,
	name string,
) string {
	marker := join.Empty(name, `="`)
	_, after, okay := strings.Cut(challenge, marker)

	if !okay {
		return ""
	}

	rest := after
	before0, _, ok0 := strings.Cut(rest, `"`)

	if !ok0 {
		return ""
	}

	return before0
}
