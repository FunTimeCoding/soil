package identity_server

import (
	"fmt"
	"github.com/google/uuid"
	"net/http"
	"time"
)

func refuse(
	w http.ResponseWriter,
	status int,
	kind string,
	code int,
	message string,
) {
	trace := uuid.New().String()
	correlation := uuid.New().String()
	now := time.Now().UTC().Format("2006-01-02 15:04:05Z")
	answer(
		w,
		status,
		map[string]any{
			"error": kind,
			"error_description": fmt.Sprintf(
				"AADSTS%d: %s Trace ID: %s Correlation ID: %s Timestamp: %s",
				code,
				message,
				trace,
				correlation,
				now,
			),
			"error_codes":    []int{code},
			"timestamp":      now,
			"trace_id":       trace,
			"correlation_id": correlation,
		},
	)
}
