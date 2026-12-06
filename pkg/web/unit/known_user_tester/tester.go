package known_user_tester

import (
	"github.com/funtimecoding/soil/pkg/web/authorization/known_user/store"
	"testing"
)

type Tester struct {
	t     *testing.T
	store *store.Store
}
