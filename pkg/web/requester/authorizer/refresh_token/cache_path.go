package refresh_token

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"path/filepath"
)

func (a *Authorizer) cachePath() string {
	return filepath.Join(
		a.directory,
		join.Empty(a.audience, constant.TokenCacheSuffix),
	)
}
