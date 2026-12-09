package refresh_token

import (
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"golang.org/x/oauth2"
	"os"
)

func (a *Authorizer) cache(t *oauth2.Token) error {
	b, e := json.Marshal(
		&oauth2.Token{AccessToken: t.AccessToken, Expiry: t.Expiry},
	)

	if e != nil {
		return e
	}

	path := a.cachePath()
	part := join.Empty(path, constant.DownloadPartialSuffix)

	if f := os.WriteFile(part, b, constant.TokenCacheMode); f != nil {
		return f
	}

	return os.Rename(part, path)
}
