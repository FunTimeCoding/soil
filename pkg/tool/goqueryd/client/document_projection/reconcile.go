package document_projection

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/generated/client"
	"maps"
	"slices"
)

func (p *Projection) Reconcile(
	x context.Context,
	documents []*Document,
	owned func(*client.SearchResult) bool,
) *Outcome {
	result := &Outcome{}
	listed, e := p.listing(x)

	if e != nil {
		result.Failures = append(result.Failures, e)

		return result
	}

	for _, d := range documents {
		r := listed[d.Path]
		delete(listed, d.Path)

		if p.current(d, r) {
			result.Current++

			continue
		}

		if f := p.Push(x, d); f != nil {
			result.Failures = append(result.Failures, f)

			if ended(x, f) {
				return result
			}

			continue
		}

		result.Pushed++
	}

	for _, path := range slices.Sorted(maps.Keys(listed)) {
		if !owned(listed[path]) {
			continue
		}

		if f := p.Delete(x, path); f != nil {
			result.Failures = append(result.Failures, f)

			if ended(x, f) {
				return result
			}

			continue
		}

		result.Swept++
	}

	result.Complete = true

	return result
}
