package assert

import "testing"

func NoError(
	t *testing.T,
	e error,
) {
	if e != nil {
		t.Helper()
		t.Fatal(e)
	}
}
