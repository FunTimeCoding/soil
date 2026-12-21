package errors

import "log"

func ExitMissing(
	s string,
	text string,
) {
	if s == "" {
		log.Fatalf("empty: %s", text)
	}
}
