package impression_call

import "time"

type Call struct {
	Content     string
	Source      string
	CaptureTime time.Time
}
