package lint

import (
	"fmt"
	"strings"
)

func toSingleLine(lines []string) string {
	if len(lines) == 0 {
		return ""
	}

	first := lines[0]
	before, _, okay := strings.Cut(first, "{")

	if !okay {
		return first
	}

	return fmt.Sprintf("%s {}", strings.TrimSpace(before))
}
