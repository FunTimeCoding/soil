package refresh_token

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"os"
	"path/filepath"
)

func Directory() (string, error) {
	cache, e := os.UserCacheDir()

	if e != nil {
		return "", e
	}

	return filepath.Join(cache, constant.SignInClient), nil
}
