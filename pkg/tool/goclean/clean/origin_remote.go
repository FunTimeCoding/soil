package clean

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/git"
	gitConstant "github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/funtimecoding/soil/pkg/git/remote"
	"github.com/funtimecoding/soil/pkg/git/remote/provider_map"
	"github.com/funtimecoding/soil/pkg/tool/goclean/clean/option"
)

func originRemote(
	o *option.Clean,
	m *provider_map.Map,
) (*remote.Remote, error) {
	result := git.Remote(o.Directory, m, gitConstant.OriginRemote)

	if result == nil {
		return nil, fmt.Errorf("could not identify provider: %s", o.GitLabHost)
	}

	return result, nil
}
