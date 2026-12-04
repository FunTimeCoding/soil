package mirror

import (
	"github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/go-git/go-git/v5/plumbing/transport"
	"github.com/go-git/go-git/v5/plumbing/transport/http"
)

func (m *Mirror) authentication() transport.AuthMethod {
	if m.token == "" {
		return nil
	}

	return &http.BasicAuth{Username: constant.MirrorUser, Password: m.token}
}
