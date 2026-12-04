package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/screen"
	"github.com/funtimecoding/soil/pkg/ssh/ssh_server"
	"golang.org/x/crypto/ssh"
	"testing"
	"time"
)

func TestScriptedShell(t *testing.T) {
	c := ssh_server.New(t).
		WithShell(
			func(c ssh.Channel) {
				_, e := c.Write([]byte("bravo"))
				errors.LogOnError(e)
			},
		).
		Dial()
	s := screen.New(1, 10)
	h, e := c.Shell(s)
	assert.FatalOnError(t, e)
	defer h.Close()
	assert.FatalOnError(
		t,
		s.WaitFor(
			func(l []string) bool { return l[0] == "bravo" },
			5*time.Second,
		),
	)
}
