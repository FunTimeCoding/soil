package option

import (
	"github.com/funtimecoding/soil/pkg/errors/not_configured"
	"github.com/funtimecoding/soil/pkg/ssh"
	"github.com/funtimecoding/soil/pkg/ssh/face"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/types/proxmox_instance"
)

func BuildShell(i *proxmox_instance.Instance) (face.SSHClient, error) {
	if i.SSHUser == "" || i.SSHPassword == "" {
		return nil, not_configured.Format(
			"instance %s has no SSH credentials configured",
			i.Name,
		)
	}

	return ssh.New(
		i.SSHUser,
		i.Host,
		false,
		ssh.WithPassword(i.SSHPassword),
	), nil
}
