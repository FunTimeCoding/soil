package constant

import "time"

const (
	Retries           = 2
	Backoff           = time.Second
	MaximumRetryDelay = 30 * time.Second
	RetryDelayHeader  = "Retry-After"
	MaximumRefusal    = 64 << 10
	EventField        = "event_identifier"
	RemedyField       = "remedy"
)

var NestedFields = []string{"message", "title", "detail"}
var ReasonFields = []string{
	"reason",
	"message",
	"detail",
	"error_description",
	"error",
	"errorMessages",
	"errorMessage",
	"errors",
	"title",
}
