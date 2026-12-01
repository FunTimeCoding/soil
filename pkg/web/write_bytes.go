package web

import "net/http"

func WriteBytes(
	w http.ResponseWriter,
	code int,
	b []byte,
) int {
	w.WriteHeader(code)
	result, e := w.Write(b)
	PanicOnWriteError(e)

	return result
}
