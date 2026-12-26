package deadline_writer

import "net/http/httptest"

func New() *Writer {
	return &Writer{ResponseRecorder: httptest.NewRecorder()}
}
