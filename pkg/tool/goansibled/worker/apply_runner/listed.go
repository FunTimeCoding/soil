package apply_runner

import "strings"

func listed(
	output string,
	host string,
) bool {
	for l := range strings.SplitSeq(output, "\n") {
		if strings.TrimSpace(l) == host {
			return true
		}
	}

	return false
}
