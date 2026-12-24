package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/ssh"
	"github.com/funtimecoding/soil/pkg/ssh/face"
	"github.com/funtimecoding/soil/pkg/ssh/mock_client"
	"github.com/funtimecoding/soil/pkg/ssh/mock_client/mock_shell"
	"github.com/funtimecoding/soil/pkg/ssh/shell"
	"io"
	"testing"
)

func TestClientAndItsMockKeepSSHFace(t *testing.T) {
	c := ssh.New("alfa", "alfa.example", false, ssh.WithPassword("secret"))
	m := mock_client.New()
	clients := []face.SSHClient{c, m}
	m.Close()
	assert.Count(t, 2, clients)
	assert.Integer(t, 1, m.Closed)
}

func TestShellAndItsMockKeepShellFace(t *testing.T) {
	shells := []face.SSHShell{shell.New(nil, nil), mock_shell.New(io.Discard)}
	assert.Count(t, 2, shells)
}
