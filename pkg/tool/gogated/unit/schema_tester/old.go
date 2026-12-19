package schema_tester

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/relational/schema"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/migrate"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/authentication_session"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/used_nonce"
	"gorm.io/gorm"
	"testing"
)

func Old(t *testing.T) *gorm.DB {
	t.Helper()
	d := lite.NewMemory()
	migrate.AutoMigrate(d)
	schema.RenameColumns(
		d,
		authentication_session.Stub(),
		map[string]string{
			constant.AuthenticationTimeColumn: constant.OldAuthenticationTimeColumn,
			constant.LastUseTimeColumn:        constant.OldLastUseTimeColumn,
			constant.CreateTimeColumn:         constant.OldCreateTimeColumn,
		},
	)
	schema.RenameColumns(
		d,
		used_nonce.Stub(),
		map[string]string{
			constant.ExpireTimeColumn: constant.OldExpireTimeColumn,
		},
	)
	schema.RenameIndexes(
		d,
		used_nonce.Stub(),
		map[string]string{
			constant.UsedNonceExpireIndex: constant.OldUsedNonceExpireIndex,
		},
	)

	for _, s := range []string{
		constant.FixtureOldAuthenticationSessionRow,
		constant.FixtureOldUsedNonceRow,
	} {
		errors.PanicOnError(d.Exec(s).Error)
	}

	return d
}
