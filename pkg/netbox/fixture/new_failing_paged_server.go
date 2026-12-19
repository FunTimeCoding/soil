package fixture

import "net/http/httptest"

func NewFailingPagedServer(
	names []string,
	failure int,
) *httptest.Server {
	return httptest.NewServer(servePages(names, &failure))
}
