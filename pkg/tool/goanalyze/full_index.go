package goanalyze

import (
	"github.com/funtimecoding/soil/pkg/lint/analyzer/unclosed_resource"
	"github.com/funtimecoding/soil/pkg/lint/face"
	"github.com/funtimecoding/soil/pkg/lint/fact"
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"golang.org/x/tools/go/packages"
	"io"
	"slices"
)

func fullIndex(
	root string,
	raw []*packages.Package,
	snapshot *index.Snapshot,
	notice io.Writer,
) ([]*packages.Package, *face.Set, *unclosed_resource.Summaries) {
	loaded := resolve.PreferTestVariants(raw)
	reached := loadReached(root, snapshot.Graph().Tags, loaded, notice)

	return loaded,
		face.New(loaded, face.WithIndex(snapshot)),
		unclosed_resource.NewSummaries(
			slices.Concat(loaded, reached),
			index.Externals[*fact.Summary](snapshot, unclosed_resource.Kind())...,
		)
}
