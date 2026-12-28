package document_projection

import (
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/domain/content_hash"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/generated/client"
	"maps"
	"slices"
)

func (p *Projection) current(
	d *Document,
	r *client.SearchResult,
) bool {
	if r == nil || r.Hash != content_hash.Sum(d.Body) || r.Metadata == nil {
		return false
	}

	expected := map[string][]string{}
	maps.Copy(expected, d.Metadata)
	expected[constant.SourceType] = []string{p.sourceType}

	return maps.EqualFunc(expected, *r.Metadata, slices.Equal)
}
