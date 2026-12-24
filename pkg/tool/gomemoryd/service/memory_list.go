package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_list"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Service) MemoryList(
	x context.Context,
	memoryType string,
	tag string,
	scope string,
	page int,
) (*memory_list.List, error) {
	result := memory_list.New(
		memoryType,
		tag,
		scope,
		max(page, 1),
		constant.MemoryPageLimit,
	)
	memories, e := s.store.ListMemories(
		x,
		memoryType,
		tag,
		listScope(scope),
		true,
	)

	if e != nil {
		return nil, e
	}

	visible := make([]memory_record.MemorySummary, 0, len(memories))

	for _, m := range memories {
		if !s.isHidden(m.Tags) {
			visible = append(visible, m)
		}
	}

	result.Total = len(visible)
	offset := (result.Page - 1) * result.Limit

	if offset < result.Total {
		result.Memories = visible[offset:min(offset+result.Limit, result.Total)]
	}

	result.Scopes, e = s.store.ListScopes(x)

	if e != nil {
		return nil, e
	}

	return result, nil
}
