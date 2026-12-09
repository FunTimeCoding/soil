package open_server_tester

import "net/http/httptest"

func (o *Tester) Serve(
	method string,
	path string,
) *httptest.ResponseRecorder {
	o.t.Helper()
	result := httptest.NewRecorder()
	o.mux.ServeHTTP(result, httptest.NewRequest(method, path, nil))

	return result
}
