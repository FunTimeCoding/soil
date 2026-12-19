package fixture

import "net/http/httptest"

func NewPagedServer(names []string) *httptest.Server {
	return httptest.NewServer(servePages(names, nil))
}
