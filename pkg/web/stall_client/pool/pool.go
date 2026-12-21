package pool

import "net/http"

type Pool struct {
	transport      *http.Transport
	exchange       *http.Client
	manualRedirect *http.Client
	stream         *http.Client
}
