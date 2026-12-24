package store_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store"
	"testing"
)

type Tester struct {
	*store.Store
	path          string
	searchFixture bool
	taggedFixture bool
	t             *testing.T
}
