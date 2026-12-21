package tab_tracker_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/external/tab_tracker"
	"testing"
	"time"
)

type Tester struct {
	Map *tab_tracker.Tracker
	now time.Time
	t   *testing.T
}
