package refresh_token

import (
	"encoding/json"
	"golang.org/x/oauth2"
	"os"
)

func (a *Authorizer) cached() *oauth2.Token {
	b, e := os.ReadFile(a.cachePath())

	if e != nil {
		return nil
	}

	var result oauth2.Token

	if json.Unmarshal(b, &result) != nil {
		return nil
	}

	return &result
}
