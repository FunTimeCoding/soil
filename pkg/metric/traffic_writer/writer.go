package traffic_writer

import "net/http"

type Writer struct {
	response http.ResponseWriter
	request  *http.Request
	opened   func()
	status   int
	stream   bool
}
