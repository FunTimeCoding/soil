package service

import (
	"context"
	goclaudedConstant "github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/store/subscription"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/types/subscription_query"
	"github.com/mattermost/mattermost/server/public/model"
)

func (s *Service) Subscribe(
	x context.Context,
	p *model.Post,
	callsign string,
	alias string,
	d goclaudedConstant.Delivery,
) (*subscription.Subscription, bool, error) {
	if e := s.requireSubscriptions(); e != nil {
		return nil, false, e
	}

	root := p.Id

	if p.RootId != "" {
		root = p.RootId
	}

	existing, e := s.store.Subscriptions(x, subscription_query.New().Root(root))

	if e != nil {
		return nil, false, e
	}

	for _, v := range existing {
		if v.Callsign == callsign {
			return &v, true, nil
		}
	}

	result := subscription.New(callsign, root, p.ChannelId, alias)
	result.Delivery = string(d)

	if f := s.store.Create(x, result); f != nil {
		return nil, false, f
	}

	s.watcher.Index(context.WithoutCancel(x), root)

	return result, false, nil
}
