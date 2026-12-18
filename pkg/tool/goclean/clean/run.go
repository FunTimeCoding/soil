package clean

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	gitConstant "github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclean/clean/option"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"strings"
)

func Run(x context.Context, o *option.Clean) error {
	o.GitLabHost = strings.TrimPrefix(o.GitLabHost, webConstant.SecurePrefix)
	m := providerMap(o)
	r, e := originRemote(o, m)

	if e != nil {
		return e
	}

	switch r.Provider {
	case gitConstant.GitHubProvider:
		return Hub(x, o, r)
	case gitConstant.GitLabProvider:
		return Lab(x, o, r)
	case gitConstant.UnknownProvider:
		console.Line("Unknown provider, nothing to clean")
	}

	return nil
}
