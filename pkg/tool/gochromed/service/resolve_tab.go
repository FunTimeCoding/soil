package service

import (
	"github.com/funtimecoding/soil/pkg/browser/chromium/tab"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/types/selector"
)

func (s *Service) resolveTab(v *selector.Selector) (*tab.Tab, error) {
	tabs, e := s.Tabs()

	if e != nil {
		return nil, e
	}

	return matchTab(tabs, v)
}
