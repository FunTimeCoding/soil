package usage

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/chromium"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/site"
	"time"
)

func (s *Service) PollUsage(x context.Context) []error {
	if !chromium.ListeningEnvironment() {
		s.logger.Structured("usage poll skipped", "reason", "browser")

		return nil
	}

	browser := site.Attach(x, s.browser)
	browser.ClickRefresh(x)
	time.Sleep(2 * time.Second)
	browser.OpenWeek(x)
	time.Sleep(time.Second)

	if e := s.RecordUsagePage(x, browser.ReadUsage(x)); e != nil {
		return []error{e}
	}

	return nil
}
