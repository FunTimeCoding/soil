package pool

import "net/http"

func (p *Pool) ExchangeClient() *http.Client {
	return p.exchange
}
