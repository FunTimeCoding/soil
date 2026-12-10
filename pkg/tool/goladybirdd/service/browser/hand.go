package browser

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/request"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/response"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
)

func (s *Service) hand(
	x context.Context,
	tab string,
	kind string,
	expected string,
	first any,
	second any,
) error {
	result, e := peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) ([]byte, error) {
			return s.client.CallFunction(
				y,
				tab,
				constant.CredentialReceive,
				request.NewText(s.secret),
				request.NewText(kind),
				first,
				second,
			)
		},
	)

	if e != nil {
		return e
	}

	v := response.NewRemoteValue()

	if f := notation.DecodeBytes(result, v); f != nil {
		return f
	}

	var answer string

	if notation.DecodeBytes(v.Value, &answer) != nil || answer != expected {
		return unexpected.Format("page answered %s with %s", kind, v.Value)
	}

	return nil
}
