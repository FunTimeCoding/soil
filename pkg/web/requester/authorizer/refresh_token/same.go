package refresh_token

import "golang.org/x/oauth2"

func same(
	t *oauth2.Token,
	u *oauth2.Token,
) bool {
	return t != nil && u != nil && t.AccessToken == u.AccessToken
}
