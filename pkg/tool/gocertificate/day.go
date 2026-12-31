package gocertificate

import "time"

func day(t time.Time) string {
	return t.Format(time.DateOnly)
}
