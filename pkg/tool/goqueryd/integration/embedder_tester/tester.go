package embedder_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/unit/service_tester"
	"testing"
)

type Tester struct {
	service *service_tester.Tester
	t       *testing.T
}
