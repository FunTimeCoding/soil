package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/ssh"
	"github.com/funtimecoding/soil/pkg/ssh/ssh_server"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"golang.org/x/crypto/ssh/knownhosts"
	"net"
	"path/filepath"
	"strconv"
	"testing"
)

func TestSecureDialNegotiatesKeyTypeKnownHostsHolds(t *testing.T) {
	s := ssh_server.New(t)
	d := t.TempDir()
	system_tester.New(t).Write(
		d,
		"known_hosts",
		knownhosts.Line(
			[]string{
				knownhosts.Normalize(
					net.JoinHostPort("127.0.0.1", strconv.Itoa(s.Port)),
				),
			},
			s.HostKey,
		),
	)
	c := ssh.New("alfa", "127.0.0.1", true, ssh.WithPassword(s.Password)).
		WithPort(s.Port).
		WithKnownHosts(filepath.Join(d, "known_hosts"))
	defer c.Close()
	assert.NoError(t, c.Dial(t.Context()))
}

func TestSecureDialRefusesUnknownHost(t *testing.T) {
	s := ssh_server.New(t)
	d := t.TempDir()
	system_tester.New(t).Write(d, "known_hosts", "")
	c := ssh.New("alfa", "127.0.0.1", true, ssh.WithPassword(s.Password)).
		WithPort(s.Port).
		WithKnownHosts(filepath.Join(d, "known_hosts"))
	defer c.Close()
	assert.Error(t, c.Dial(t.Context()))
}

func TestSecureDialRefusesMissingKnownHostsPath(t *testing.T) {
	s := ssh_server.New(t)
	c := ssh.New("alfa", "127.0.0.1", true, ssh.WithPassword(s.Password)).
		WithPort(s.Port)
	defer c.Close()
	assert.Error(t, c.Dial(t.Context()))
}
