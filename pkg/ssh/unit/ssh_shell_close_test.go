package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/screen"
	"github.com/funtimecoding/soil/pkg/ssh/ssh_server"
	"github.com/funtimecoding/soil/pkg/ssh/unit/held_writer"
	"golang.org/x/crypto/ssh"
	"testing"
	"time"
)

func TestShellOutputCompleteAfterClose(t *testing.T) {
	c := ssh_server.New(t).
		WithShell(
			func(c ssh.Channel) {
				_, e := c.Write([]byte("bravo"))
				errors.LogOnError(e)
			},
		).
		Dial()
	s := screen.New(1, 10)
	w := held_writer.New(s, 100*time.Millisecond)
	h, e := c.Shell(w)
	assert.FatalOnError(t, e)

	select {
	case <-w.Started():
	case <-time.After(5 * time.Second):
		t.Fatal("no shell output")
	}

	h.Close()
	assert.Strings(t, []string{"bravo"}, s.Lines())
}
