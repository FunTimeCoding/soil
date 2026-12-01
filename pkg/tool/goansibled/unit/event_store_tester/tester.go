package event_store_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/goansibled/event_store"
	"gorm.io/gorm"
	"testing"
)

type Tester struct {
	t      *testing.T
	mapper *gorm.DB
	Events *event_store.Store
}
