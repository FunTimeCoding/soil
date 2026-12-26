package goanalyze

import (
	"github.com/funtimecoding/soil/pkg/lint/analyzer/unclosed_resource"
	"github.com/funtimecoding/soil/pkg/lint/face"
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"golang.org/x/tools/go/packages"
)

func persisted(
	raw []*packages.Package,
	handle *index.Snapshot,
) ([]*packages.Package, *face.Set, *unclosed_resource.Summaries) {
	loaded := resolve.PreferTestVariants(raw)

	return loaded,
		face.New(loaded, face.WithWorkspace(handle)),
		unclosed_resource.NewSummaries(
			loaded,
			unclosed_resource.WithWorkspace(handle),
		)
}
