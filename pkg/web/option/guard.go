package option

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/web/authorization/access_token"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"net/http"
)

func (w *Web) Guard(
	m *http.ServeMux,
	r face.Reporter,
	audience string,
) (*guard.Mux, func()) {
	result := guard.New(m, w.ServiceTokens)
	var release []func()

	if w.Issuer != "" {
		v := access_token.New(w.Issuer, audience)

		if w.Trust != nil {
			v.WithTrust(w.Trust)
		}

		result.WithVerifier(v)
		release = append(release, v.Close)
	}

	if w.Authorization != nil {
		c := w.Authorization().WithReporter(r)
		c.Mount(result)
		release = append(release, c.Close)
	}

	return result, func() {
		for _, f := range release {
			f()
		}
	}
}
