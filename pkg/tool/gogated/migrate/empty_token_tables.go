package migrate

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/access_token"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/authorization_code"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/open_identity_session"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/proof_key"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/refresh_token"
	"gorm.io/gorm"
)

func emptyTokenTables(d *gorm.DB) {
	m := d.Migrator()

	for _, model := range []any{
		authorization_code.Stub(),
		access_token.Stub(),
		refresh_token.Stub(),
		proof_key.Stub(),
		open_identity_session.Stub(),
	} {
		if !m.HasTable(model) || m.HasColumn(model, "granted_audiences") {
			continue
		}

		errors.PanicOnError(
			d.Session(&gorm.Session{AllowGlobalUpdate: true}).
				Delete(model).Error,
		)
	}
}
