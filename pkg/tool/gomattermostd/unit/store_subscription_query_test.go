package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/types/subscription_query"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/unit/worker_tester"
	"testing"
)

func TestStoreSubscriptionQueryUnsetRefused(t *testing.T) {
	s := worker_tester.New(t).Store()
	_, e := s.Subscriptions(t.Context(), subscription_query.New())
	assert.String(t, "a subscription query names no criterion", e.Error())
}
