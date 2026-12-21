package store_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/goansibled/store"
	"gorm.io/gorm"
	"testing"
)

type Tester struct {
	t      *testing.T
	mapper *gorm.DB
	Events *store.Store
}
