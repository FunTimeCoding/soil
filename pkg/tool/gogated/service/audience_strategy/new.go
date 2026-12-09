package audience_strategy

import "github.com/ory/fosite/handler/oauth2"

func New(inner oauth2.CoreStrategy) *Strategy {
	return &Strategy{CoreStrategy: inner}
}
