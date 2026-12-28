package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/client/document_projection"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/generated/client"
	"maps"
	"slices"
)

func (s *Service) Reconcile(x context.Context) []error {
	memories, e := s.store.ListMemories(x, "", "", constant.AllScope, false)

	if e != nil {
		return []error{e}
	}

	known := map[string]bool{}
	documents := map[string][]*document_projection.Document{}

	for _, m := range memories {
		full, f := s.store.GetMemory(x, m.Identifier)

		if f != nil {
			return []error{f}
		}

		known[memoryPath(full.Identifier)] = true
		collection := ScopeCollection(full.Scope)
		indexed := documents[collection]

		if s.indexable(full) {
			indexed = append(indexed, memoryDocument(full))
		}

		documents[collection] = indexed
	}

	var failed []error

	for _, collection := range slices.Sorted(maps.Keys(documents)) {
		o := s.projection(collection).Reconcile(
			x,
			documents[collection],
			func(r *client.SearchResult) bool { return known[r.Path] },
		)
		s.metric.CountReconcile(collection, o)
		failed = append(failed, o.Failures...)

		if !o.Complete {
			return failed
		}
	}

	return failed
}
