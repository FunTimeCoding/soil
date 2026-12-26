package limited_writer

import (
	"net/http"
	"time"
)

type Writer struct {
	response   http.ResponseWriter
	flusher    http.Flusher
	controller *http.ResponseController
	limit      time.Duration
	failure    error
}
