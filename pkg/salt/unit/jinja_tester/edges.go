package jinja_tester

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/state_reader"
	"strings"
)

func (s *Tester) Edges(name string) []string {
	s.t.Helper()
	result := []string{}

	for _, e := range state_reader.New().Read(s.Template(name)) {
		parts := []string{edgeKindName(e.Kind)}

		if e.Owner != "" {
			parts = append(parts, fmt.Sprintf("of %s", e.Owner))
		}

		if e.Requisite != "" {
			parts = append(parts, e.Requisite)
		}

		if e.Incoming {
			parts = append(parts, constant.KeywordMembership)
		}

		if e.Module != "" {
			parts = append(parts, fmt.Sprintf("%s:", e.Module))
		}

		parts = append(parts, e.Target, fmt.Sprintf("line %d", e.Line))

		for _, g := range e.Guards {
			parts = append(parts, fmt.Sprintf("[%s]", guardShape(g)))
		}

		result = append(result, strings.Join(parts, " "))
	}

	return result
}
