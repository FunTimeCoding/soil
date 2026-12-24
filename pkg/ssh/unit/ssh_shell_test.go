package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/screen"
	"github.com/funtimecoding/soil/pkg/ssh"
	"github.com/funtimecoding/soil/pkg/ssh/constant"
	"github.com/funtimecoding/soil/pkg/ssh/ssh_server"
	"testing"
)

func TestShell(t *testing.T) {
	c := ssh_server.New(t).Dial()
	s := screen.New(constant.TerminalHeight, constant.TerminalWidth)
	h, e := c.Shell(s)
	assert.NoError(t, e)
	defer h.Close()
	assert.NoError(t, h.Send([]byte("alfa\r\n")))
	assert.Eventually(t, func() bool { return s.Lines()[0] == "alfa" })
}

func TestKeyExchanges(t *testing.T) {
	s := ssh_server.New(t, "diffie-hellman-group14-sha1")
	refused := ssh.New("alfa", "127.0.0.1", false, ssh.WithPassword(s.Password)).
		WithPort(s.Port).
		WithKeyExchanges("diffie-hellman-group14-sha256")
	defer refused.Close()
	assert.Error(t, refused.Dial(t.Context()))
	accepted := ssh.New(
		"alfa",
		"127.0.0.1",
		false,
		ssh.WithPassword(s.Password),
	).
		WithPort(s.Port).
		WithKeyExchanges("diffie-hellman-group14-sha1")
	assert.NoError(t, accepted.Dial(t.Context()))
	accepted.Close()
}
