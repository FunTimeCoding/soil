package transaction_tester

import (
	"database/sql"
	"errors"
	"github.com/funtimecoding/soil/pkg/relational/constant"
	"gorm.io/gorm"
	"testing"
	"time"
)

func AwaitRolledBack(
	t *testing.T,
	d *gorm.DB,
) {
	t.Helper()

	for range 1000 {
		if errors.Is(
			d.WithContext(t.Context()).Exec(constant.FixtureEventCount).Error,
			sql.ErrTxDone,
		) {
			return
		}

		time.Sleep(time.Millisecond)
	}

	t.Fatal("the transaction was never rolled back")
}
