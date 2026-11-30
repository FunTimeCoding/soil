package tab_map_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/tab_map"
	"testing"
	"time"
)

type Tester struct {
	Map *tab_map.Map
	now time.Time
	t   *testing.T
}
