package impression_outbox

import "time"

func New(
	source string,
	content string,
	captureTime time.Time,
) *Impression {
	return &Impression{
		Source:      source,
		Content:     content,
		CaptureTime: captureTime,
	}
}
