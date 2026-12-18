package stop_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"time"
)

func (s *Tester) ExpectQuickStop() {
	s.t.Helper()
	started := time.Now()
	s.served.Lifecycle.Close()
	assert.True(s.t, time.Since(started) < webConstant.ShutdownTestTimeout/2)
}
