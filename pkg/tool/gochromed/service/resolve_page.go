package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/chromium/tab"
	browserConstant "github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/types/selector"
)

func (s *Service) resolvePage(
	x context.Context,
	v *selector.Selector,
) (*tab.Tab, error) {
	tabs, e := s.Tabs(x)

	if e != nil {
		return nil, e
	}

	var pages []*tab.Tab

	for _, t := range tabs {
		if t.Type == browserConstant.ChromiumPageTabType {
			pages = append(pages, t)
		}
	}

	return matchTab(pages, v)
}
