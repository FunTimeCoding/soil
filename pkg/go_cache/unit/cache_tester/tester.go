package cache_tester

import (
	"github.com/funtimecoding/soil/pkg/system/mock_process_client"
	"github.com/funtimecoding/soil/pkg/time/clock_tester"
	"testing"
)

type Tester struct {
	t         *testing.T
	Directory string
	Temporary string
	Clock     *clock_tester.Clock
	Processes *mock_process_client.Client
}
