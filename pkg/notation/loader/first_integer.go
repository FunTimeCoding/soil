package loader

import "regexp"

func FirstInteger(s string) string {
	return regexp.MustCompile(`\d+`).FindAllString(s, -1)[0]
}
