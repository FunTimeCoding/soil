package client

import "github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"

func instanceParameter(instance string) *client.Instance {
	if instance == "" {
		return nil
	}

	return &instance
}
