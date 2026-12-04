package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/screen"
	"github.com/funtimecoding/soil/pkg/ssh/mock_client"
	"testing"
)

func TestMockShellStreamShown(t *testing.T) {
	m := mock_client.New(t)
	m.SetStream([]byte("alfa\r\nbravo"))
	s := screen.New(3, 10)
	h, e := m.Shell(s)
	assert.FatalOnError(t, e)
	assert.Strings(t, []string{"alfa", "bravo", ""}, s.Lines())
	assert.FatalOnError(t, h.Send([]byte("charlie")))
	h.Close()
	assert.Count(t, 1, m.Shells)
	assert.String(t, "charlie", string(m.Shells[0].Sent[0]))
	assert.Integer(t, 1, m.Shells[0].Closed)
	assert.FatalOnError(t, m.Shells[0].Output([]byte("\r\ndelta")))
	assert.Strings(t, []string{"alfa", "bravo", "delta"}, s.Lines())
}

func TestMockShellFailure(t *testing.T) {
	m := mock_client.New(t)
	m.Fail(m.Shell, errors.New("refused"))
	_, e := m.Shell(screen.New(1, 1))
	assert.Error(t, e)
	assert.Count(t, 0, m.Shells)
}
