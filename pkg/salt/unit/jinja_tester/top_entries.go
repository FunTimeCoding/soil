package jinja_tester

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/salt/top_reader"
	"strings"
)

func (s *Tester) TopEntries(name string) []string {
	s.t.Helper()
	entries, e := top_reader.New().Read(s.Template(name))
	assert.FatalOnError(s.t, e)
	result := []string{}

	for _, entry := range entries {
		parts := []string{
			entry.Environment,
			entry.Target,
			entry.Match,
			entry.State,
		}

		for _, g := range entry.Guards {
			parts = append(parts, fmt.Sprintf("[%s]", guardShape(g)))
		}

		result = append(result, strings.Join(parts, " "))
	}

	return result
}
