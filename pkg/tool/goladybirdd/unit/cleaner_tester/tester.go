package cleaner_tester

import (
	"github.com/funtimecoding/soil/pkg/browser/ladybird/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/service/cleaner"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/unit/tab_tracker_tester"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/unit/whitelist_tester"
	"testing"
)

type Tester struct {
	Client    *mock_client.Client
	Tabs      *tab_tracker_tester.Tester
	Whitelist *whitelist_tester.Tester
	service   *cleaner.Service
	t         *testing.T
}
