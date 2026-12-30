package service_tester

import "time"

func (t *Tester) now() time.Time {
	return time.Now().Add(t.Later)
}
