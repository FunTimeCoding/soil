package target_match

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"strings"
)

func compoundEngine(token string) (string, string, string, bool) {
	prefix, pattern, found := strings.Cut(token, constant.CompoundMarker)

	if !found || prefix == "" || pattern == "" {
		return "", "", "", false
	}

	letter := prefix[:1]

	if !strings.Contains(constant.CompoundEngines, letter) {
		return "", "", "", false
	}

	switch {
	case len(prefix) == 1:
		return letter, constant.GrainDelimiter, pattern, true
	case len(prefix) == 2 && strings.Contains(constant.DelimitedEngines, letter):
		return letter, prefix[1:], pattern, true
	}

	return "", "", "", false
}
