package service

import "strings"

func tenantList(s string) []string {
	var result []string

	for t := range strings.SplitSeq(s, ",") {
		if t = strings.TrimSpace(t); t != "" {
			result = append(result, t)
		}
	}

	return result
}
