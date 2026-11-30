package whitelist_tester

import (
	"github.com/funtimecoding/soil/pkg/event/mock_notifier"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/service/whitelist"
	"testing"
)

type Tester struct {
	Profile  string
	Notifier *mock_notifier.Notifier
	service  *whitelist.Service
	t        *testing.T
}
