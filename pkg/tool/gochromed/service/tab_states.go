package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/chromium/tab"
	browserConstant "github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/constant"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/types/selector"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/types/state"
	"sync"
)

func (s *Service) TabStates(
	x context.Context,
	v *selector.Selector,
	includeLoaded bool,
) (*state.Summary, error) {
	if !v.Empty() {
		return s.selectedTabState(x, v)
	}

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

	probed := make([]*state.State, len(pages))
	var failure error
	var mutex sync.Mutex
	var group sync.WaitGroup

	for i, t := range pages {
		group.Add(1)
		go func(
			i int,
			t *tab.Tab,
		) {
			defer group.Done()
			v, f := s.tabState(x, t)

			if f != nil {
				mutex.Lock()
				defer mutex.Unlock()

				if failure == nil {
					failure = f
				}

				return
			}

			probed[i] = v
		}(i, t)
	}

	group.Wait()

	if failure != nil {
		return nil, failure
	}

	loaded := 0
	var result []*state.State

	for _, v := range probed {
		if v.Ready == constant.TabStateLoaded {
			loaded++

			if !includeLoaded {
				continue
			}
		}

		result = append(result, v)
	}

	return state.NewSummary(len(probed), loaded, result), nil
}
