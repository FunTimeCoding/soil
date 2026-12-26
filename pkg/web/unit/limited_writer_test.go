package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/limited_writer"
	"github.com/funtimecoding/soil/pkg/web/unit/deadline_writer"
	"net"
	"net/http/httptest"
	"testing"
	"time"
)

func TestLimitedWriteFailsOnceDeadlineRefused(t *testing.T) {
	r := deadline_writer.New()
	w := limited_writer.New(r, r, time.Second)
	_, e := w.Write([]byte("alfa"))
	assert.NoError(t, e)
	r.Failure = net.ErrClosed
	w.Flush()
	_, f := w.Write([]byte("bravo"))
	assert.True(t, errors.Is(f, net.ErrClosed))
	assert.String(t, "alfa", r.Body.String())
}

func TestLimitedWriteWithoutDeadlineSupportWrites(t *testing.T) {
	r := httptest.NewRecorder()
	_, e := limited_writer.New(r, r, time.Second).Write([]byte("alfa"))
	assert.NoError(t, e)
	assert.String(t, "alfa", r.Body.String())
}
