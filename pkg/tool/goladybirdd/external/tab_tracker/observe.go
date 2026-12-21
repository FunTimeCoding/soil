package tab_tracker

import (
	browserConstant "github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/message"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/response"
	"github.com/funtimecoding/soil/pkg/notation"
)

func (m *Tracker) Observe(r *message.Reply) bool {
	switch r.Method {
	case browserConstant.LadybirdLoadEvent,
		browserConstant.LadybirdFragmentNavigatedEvent,
		browserConstant.LadybirdHistoryUpdatedEvent:
		v := response.NewNavigation()

		if notation.DecodeBytes(r.Parameters, v) == nil {
			m.visit(v.Context, v.Locator, true)
		}
	case browserConstant.LadybirdRequestEvent:
		v := response.NewRequestEvent()

		if notation.DecodeBytes(r.Parameters, v) != nil {
			return false
		}

		if m.Cleaner(v.Context) {
			return v.IsBlocked
		}

		m.visit(v.Context, v.Request.Locator, false)
	case browserConstant.LadybirdDestroyedEvent:
		v := response.NewNavigation()

		if notation.DecodeBytes(r.Parameters, v) == nil {
			m.close(v.Context)
		}
	}

	return false
}
