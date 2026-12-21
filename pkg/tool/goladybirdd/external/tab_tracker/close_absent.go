package tab_tracker

import "github.com/funtimecoding/soil/pkg/browser/ladybird/types/response"

func (m *Tracker) CloseAbsent(
	known []string,
	tree []*response.Context,
) {
	present := map[string]bool{}
	pending := tree

	for len(pending) > 0 {
		v := pending[0]
		pending = append(pending[1:], v.Children...)
		present[v.Identifier] = true
	}

	for _, v := range known {
		if !present[v] {
			m.close(v)
		}
	}
}
