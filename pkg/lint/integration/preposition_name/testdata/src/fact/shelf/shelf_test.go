package shelf

import "testing"

func TestList(t *testing.T) {
	doneAfter := ListOf(nil)

	if doneAfter != nil {
		t.Fail()
	}
}
