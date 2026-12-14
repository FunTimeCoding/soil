package module_tester

import "os"

func (t *Tester) AssertPresent(path string) {
	t.t.Helper()

	if _, e := os.Lstat(path); e != nil {
		t.t.Errorf("expected %s present: %v", path, e)
	}
}
