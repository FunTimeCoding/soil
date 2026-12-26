package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web"
	"github.com/funtimecoding/soil/pkg/web/unit/failing_writer"
	"github.com/funtimecoding/soil/pkg/web/unit/write_tester"
	"net/http"
	"testing"
)

func TestWriteBytesToClientThatLeftIsNotCaptured(t *testing.T) {
	assert.Integer(
		t,
		0,
		write_tester.Captured(
			t,
			failing_writer.BrokenPipe(),
			func(w http.ResponseWriter) {
				web.WriteBytes(w, http.StatusOK, []byte("alfa"))
			},
		),
	)
}

func TestEncodeToClientThatLeftIsNotCaptured(t *testing.T) {
	assert.Integer(
		t,
		0,
		write_tester.Captured(
			t,
			failing_writer.BrokenPipe(),
			func(w http.ResponseWriter) {
				web.Encode(w, map[string]string{"alfa": "bravo"})
			},
		),
	)
}

func TestWriteBytesPastItsDeadlineIsNotCaptured(t *testing.T) {
	assert.Integer(
		t,
		0,
		write_tester.Captured(
			t,
			failing_writer.DeadlinePassed(),
			func(w http.ResponseWriter) {
				web.WriteBytes(w, http.StatusOK, []byte("alfa"))
			},
		),
	)
}

func TestWriteBytesFaultIsStillCaptured(t *testing.T) {
	assert.Integer(
		t,
		1,
		write_tester.Captured(
			t,
			errors.New("disk full"),
			func(w http.ResponseWriter) {
				web.WriteBytes(w, http.StatusOK, []byte("alfa"))
			},
		),
	)
}
