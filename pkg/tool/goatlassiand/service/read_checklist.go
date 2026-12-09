package service

import (
	"context"
	atlassianConstant "github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/types/checklist_item"
)

func (s *Service) ReadChecklist(
	x context.Context,
	key string,
) ([]*checklist_item.Item, error) {
	i, e := s.Issue(x, key)

	if e != nil {
		return nil, e
	}

	value := i.CustomValue(constant.ChecklistField)

	if value == "" ||
		value == atlassianConstant.JiraNilValue ||
		value == atlassianConstant.JiraUnknownField ||
		value == atlassianConstant.JiraUnknownValue {
		return nil, nil
	}

	return checklist_item.Parse(value), nil
}
