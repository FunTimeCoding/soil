package digest_server

import "strings"

func fields(header string) map[string]string {
	result := map[string]string{}

	for _, pair := range strings.Split(header, ",") {
		k, v, okay := strings.Cut(strings.TrimSpace(pair), "=")

		if okay {
			result[k] = strings.Trim(v, `"`)
		}
	}

	return result
}
