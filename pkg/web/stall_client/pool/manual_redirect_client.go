package pool

import "net/http"

func (p *Pool) ManualRedirectClient() *http.Client {
	return p.manualRedirect
}
