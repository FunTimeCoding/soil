package browser

import (
	"context"
	browserConstant "github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/message"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/response"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/types/page_request"
)

func (s *Service) Credential(
	x context.Context,
	r *message.Reply,
) error {
	m := response.NewMessage()

	if e := notation.DecodeBytes(r.Parameters, m); e != nil {
		return e
	}

	if m.Channel != constant.CredentialChannel {
		return nil
	}

	var text string

	if m.Value.Type != browserConstant.LadybirdStringValue ||
		notation.DecodeBytes(m.Value.Value, &text) != nil {
		return unexpected.Format("credential message: %s", r.Parameters)
	}

	q := page_request.New()

	if e := notation.DecodeBytes([]byte(text), q); e != nil {
		return unexpected.Format("credential request: %s", text)
	}

	switch q.Kind {
	case constant.OffersKind:
		return s.offer(x, m.Source.Context)
	case constant.FillKind:
		return s.fillLogin(x, m.Source.Context, q)
	}

	return unexpected.Format("credential request kind: %s", q.Kind)
}
