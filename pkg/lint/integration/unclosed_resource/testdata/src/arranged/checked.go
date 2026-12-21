package example

import (
	"example/errors"
	"net/http"
	"testing"
)

func newCheckedHandle(t *testing.T) *Handle {
	r, _ := http.Get("http://example.com")
	result := &Handle{response: r}
	t.Cleanup(func() { errors.Panic(result.Close()) })

	return result
}

func UseCheckedArranged(t *testing.T) {
	h := newCheckedHandle(t)
	h.Ping()
}

func release() {}

func newReleasedHandle(t *testing.T) *Handle {
	r, _ := http.Get("http://example.com")
	result := &Handle{response: r}
	t.Cleanup(
		func() {
			release()
			errors.Panic(result.Close())
		},
	)

	return result
}

func UseReleasedArranged(t *testing.T) {
	h := newReleasedHandle(t)
	h.Ping()
}
