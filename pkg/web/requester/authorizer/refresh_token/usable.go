package refresh_token

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"golang.org/x/oauth2"
	"time"
)

func usable(t *oauth2.Token) bool {
	return t != nil &&
		t.AccessToken != "" &&
		time.Until(t.Expiry) > constant.TokenRefreshMargin
}
