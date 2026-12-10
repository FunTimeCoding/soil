package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/chromium/tab"
	browserConstant "github.com/funtimecoding/soil/pkg/browser/constant"
)

func (s *Service) frames(
	x context.Context,
	identifier string,
) []*tab.Tab {
	tabs, e := s.Tabs(x)

	if e != nil {
		return nil
	}

	var result []*tab.Tab

	for _, t := range tabs {
		if t.Type == browserConstant.ChromiumIframeTabType &&
			t.ParentIdentifier == identifier {
			result = append(result, t)
		}
	}

	return result
}
