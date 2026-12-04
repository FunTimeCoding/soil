package jinja_tester

import "github.com/funtimecoding/soil/pkg/salt/top_reader"

func (s *Tester) TopFailure(name string) string {
	s.t.Helper()
	_, e := top_reader.New().Read(s.Template(name))

	if e == nil {
		s.t.Fatalf("%s read without failure", name)
	}

	return e.Error()
}
