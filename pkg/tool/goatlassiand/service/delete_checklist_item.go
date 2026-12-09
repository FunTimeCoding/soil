package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/types/checklist_item"
)

func (s *Service) DeleteChecklistItem(
	x context.Context,
	key string,
	index int,
) ([]*checklist_item.Item, error) {
	items, e := s.ReadChecklist(x, key)

	if e != nil {
		return nil, e
	}

	if f := checklistAt(items, index); f != nil {
		return nil, f
	}

	items = append(items[:index-1], items[index:]...)

	for j := range items {
		items[j].Index = j + 1
	}

	if f := s.WriteChecklist(x, key, items); f != nil {
		return nil, f
	}

	return items, nil
}
