package base

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/chromium/tab"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
)

func (s *Stack) tabs() []*tab.Tab {
	r := requester.New(locator.New("localhost").Port(s.Port).Insecure()).
		WithClient(s.pool.ExchangeClient())
	defer r.Close()
	b, e := r.Bytes(
		context.Background(),
		request.Get(constant.ChromiumNotationPath),
	)
	errors.Panic(e)
	var result []*tab.Tab
	notation.MustDecode(string(b), &result, true)

	return result
}
