package migrate

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/access_token"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/authentication_session"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/authorization_code"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/client"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/login_session"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/open_identity_session"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/passkey"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/passkey_enrolment"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/passkey_handle"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/proof_key"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/refresh_token"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/signing_key"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/used_challenge"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/used_nonce"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/user"
	"gorm.io/gorm"
)

func AutoMigrate(d *gorm.DB) {
	renameMomentColumns(d)
	errors.PanicOnError(d.AutoMigrate(client.Stub()))
	errors.PanicOnError(d.AutoMigrate(authorization_code.Stub()))
	errors.PanicOnError(d.AutoMigrate(access_token.Stub()))
	errors.PanicOnError(d.AutoMigrate(refresh_token.Stub()))
	errors.PanicOnError(d.AutoMigrate(proof_key.Stub()))
	errors.PanicOnError(d.AutoMigrate(open_identity_session.Stub()))
	errors.PanicOnError(d.AutoMigrate(login_session.Stub()))
	errors.PanicOnError(d.AutoMigrate(authentication_session.Stub()))
	errors.PanicOnError(d.AutoMigrate(signing_key.Stub()))
	errors.PanicOnError(d.AutoMigrate(user.Stub()))
	errors.PanicOnError(d.AutoMigrate(passkey_handle.Stub()))
	errors.PanicOnError(d.AutoMigrate(passkey.Stub()))
	errors.PanicOnError(d.AutoMigrate(passkey_enrolment.Stub()))
	errors.PanicOnError(d.AutoMigrate(used_challenge.Stub()))
	errors.PanicOnError(d.AutoMigrate(used_nonce.Stub()))
}
