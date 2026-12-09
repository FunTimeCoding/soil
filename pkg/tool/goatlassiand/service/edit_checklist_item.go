package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/types/checklist_item"
)

func (s *Service) EditChecklistItem(
	x context.Context,
	key string,
	index int,
	text string,
) ([]*checklist_item.Item, error) {
	items, e := s.ReadChecklist(x, key)

	if e != nil {
		return nil, e
	}

	if f := checklistAt(items, index); f != nil {
		return nil, f
	}

	items[index-1].Text = text

	if f := s.WriteChecklist(x, key, items); f != nil {
		return nil, f
	}

	return items, nil
}
