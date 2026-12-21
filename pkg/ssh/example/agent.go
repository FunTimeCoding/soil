package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/ssh"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/secure_shell"
)

func Agent(
	x context.Context,
	host string,
) {
	s := ssh.New(system.User().Username, host, true).WithKnownHosts(
		secure_shell.KnownHostsPath(system.Home()),
	)

	if e := s.Dial(x); e != nil {
		console.Format("Dial: %v\n", e)

		return
	}

	defer s.Close()
	console.Format("Hostname: %s\n", s.Run("hostname").OutputString)
	console.Format("Uptime: %s\n", s.Run("uptime").OutputString)
	entries, e := s.ListDirectory(soil.CurrentDirectory)
	errors.Panic(e)
	console.Format("Home: %d entries\n", len(entries))
}
