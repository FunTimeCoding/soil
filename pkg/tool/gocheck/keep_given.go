package gocheck

import (
	"github.com/funtimecoding/soil/pkg/lint"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/types/check_result"
)

func keepGiven(
	r *check_result.Result,
	paths []string,
) {
	for _, s := range r.Sections {
		var kept []*concern.Concern

		for _, c := range s.Entries {
			if lint.WithinScopes(c.Path, paths) {
				kept = append(kept, c)
			}
		}

		s.Entries = kept
	}
}
