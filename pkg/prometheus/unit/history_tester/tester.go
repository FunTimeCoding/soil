package history_tester

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/recorder"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store"
	"gorm.io/gorm"
	"testing"
)

type Tester struct {
	t        *testing.T
	Store    *store.Store
	Recorder *recorder.Recorder
	database *gorm.DB
}
