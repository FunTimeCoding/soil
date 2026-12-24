package resolve

import (
	"github.com/funtimecoding/soil/pkg/source/constant"
	"github.com/funtimecoding/soil/pkg/strings/join/key_value"
	"os"
)

func workspaceEnvironment(workspace string) []string {
	if workspace == "" {
		return nil
	}

	return append(
		os.Environ(),
		key_value.Equals(constant.WorkspaceEnvironment, workspace),
	)
}
