package deadline_writer

import "net/http/httptest"

type Writer struct {
	*httptest.ResponseRecorder
	Failure error
}
