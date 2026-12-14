package module_tester

import "os"

func (t *Tester) AssertGone(path string) {
	t.t.Helper()

	if _, e := os.Lstat(path); !os.IsNotExist(e) {
		t.t.Errorf("expected %s gone: %v", path, e)
	}
}
