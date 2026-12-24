package history_tester

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/migrate"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/recorder"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store"
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"testing"
)

func New(t *testing.T) *Tester {
	t.Helper()
	d := lite.NewMemory()
	t.Cleanup(func() { relational.CloseMapper(d) })
	migrate.AutoMigrate(d.WithContext(t.Context()))
	s := store.New(d)

	return &Tester{
		t:        t,
		Store:    s,
		Recorder: recorder.New(s, constant.HistoryRetention),
		database: d,
	}
}
