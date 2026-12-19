package migrate

import (
	"github.com/funtimecoding/soil/pkg/relational/schema"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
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

func renameMomentColumns(d *gorm.DB) {
	created := map[string]string{
		constant.OldCreateTimeColumn: constant.CreateTimeColumn,
	}
	requested := map[string]string{
		constant.OldRequestTimeColumn: constant.RequestTimeColumn,
		constant.OldCreateTimeColumn:  constant.CreateTimeColumn,
	}
	expires := map[string]string{
		constant.OldExpireTimeColumn: constant.ExpireTimeColumn,
	}

	for _, model := range []any{
		client.Stub(),
		login_session.Stub(),
		signing_key.Stub(),
		passkey_handle.Stub(),
		passkey_enrolment.Stub(),
	} {
		schema.RenameColumns(d, model, created)
	}

	for _, model := range []any{
		authorization_code.Stub(),
		access_token.Stub(),
		refresh_token.Stub(),
		proof_key.Stub(),
		open_identity_session.Stub(),
	} {
		schema.RenameColumns(d, model, requested)
	}

	schema.RenameColumns(
		d,
		authentication_session.Stub(),
		map[string]string{
			constant.OldAuthenticationTimeColumn: constant.AuthenticationTimeColumn,
			constant.OldLastUseTimeColumn:        constant.LastUseTimeColumn,
			constant.OldCreateTimeColumn:         constant.CreateTimeColumn,
		},
	)
	schema.RenameColumns(
		d,
		passkey.Stub(),
		map[string]string{
			constant.OldCreateTimeColumn:  constant.CreateTimeColumn,
			constant.OldLastUseTimeColumn: constant.LastUseTimeColumn,
		},
	)
	schema.RenameColumns(
		d,
		user.Stub(),
		map[string]string{
			constant.OldCreateTimeColumn: constant.CreateTimeColumn,
			constant.OldUpdateTimeColumn: constant.UpdateTimeColumn,
		},
	)
	schema.RenameColumns(d, used_nonce.Stub(), expires)
	schema.RenameColumns(d, used_challenge.Stub(), expires)
	schema.RenameIndexes(
		d,
		used_nonce.Stub(),
		map[string]string{
			constant.OldUsedNonceExpireIndex: constant.UsedNonceExpireIndex,
		},
	)
	schema.RenameIndexes(
		d,
		used_challenge.Stub(),
		map[string]string{
			constant.OldUsedChallengeExpireIndex: constant.UsedChallengeExpireIndex,
		},
	)
}
