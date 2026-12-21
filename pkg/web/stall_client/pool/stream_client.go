package pool

import "net/http"

func (p *Pool) StreamClient() *http.Client {
	return p.stream
}
