package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/chromium/tab"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/types/selector"
)

func (s *Service) resolveTab(
	x context.Context,
	v *selector.Selector,
) (*tab.Tab, error) {
	tabs, e := s.Tabs(x)

	if e != nil {
		return nil, e
	}

	return matchTab(tabs, v)
}
