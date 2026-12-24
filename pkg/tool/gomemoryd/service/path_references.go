package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/domain/memory_reference"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/base_directory"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/path_reference"
	"slices"
	"strings"
)

func (s *Service) PathReferences(
	x context.Context,
	prefixes []string,
) ([]*path_reference.Reference, error) {
	memories, e := s.ListFullMemories(x, "", constant.AllScope)

	if e != nil {
		return nil, e
	}

	var result []*path_reference.Reference

	for _, m := range memories {
		if m.ProvenanceFile != "" {
			continue
		}

		seen := map[string]bool{}

		for _, p := range memory_reference.Paths(
			m.Content,
			base_directory.Parse(m.Metadata[constant.BaseKey]),
		) {
			if seen[p] || !slices.ContainsFunc(
				prefixes,
				func(prefix string) bool { return strings.HasPrefix(p, prefix) },
			) {
				continue
			}

			seen[p] = true
			result = append(
				result,
				path_reference.New(m.Identifier, m.Name, p, m.Tags),
			)
		}
	}

	return result, nil
}
