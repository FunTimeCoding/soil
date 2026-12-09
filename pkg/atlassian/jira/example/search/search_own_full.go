package search

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/atlassian/face"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/console/status/option"
)

func searchOwnFull(
	x context.Context,
	j face.JiraClient,
	p string,
	f *option.Format,
) {
	if true {
		console.Line("SearchFull")
		issues := j.MustSearchFull(
			x,
			"project = %s AND status != %s",
			p,
			constant.JiraClosed,
		)
		console.Format("  Count: %d\n", len(issues))

		for _, i := range issues {
			console.Format("  Issue: %s\n", i.Format(f))
		}
	}

	if true {
		console.Line("SearchLimitFull")
		issues := j.MustSearchLimitFull(
			x,
			5,
			"project = %s AND status != %s",
			p,
			constant.JiraClosed,
		)
		console.Format("  Count: %d\n", len(issues))

		for _, i := range issues {
			console.Format("  Issue: %s\n", i.Format(f))
		}
	}
}
