package migrate

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/client"
	"gorm.io/gorm"
	"slices"
	"strings"
)

func backfillClientScopes(d *gorm.DB) {
	var rows []client.Client
	errors.PanicOnError(d.Find(&rows).Error)

	for _, row := range rows {
		scopes := strings.Fields(row.Scopes)

		if !slices.Contains(scopes, constant.ScopeOpenIdentity) {
			continue
		}

		missing := false

		for _, s := range []string{constant.ScopeProfile, constant.ScopeEmail} {
			if !slices.Contains(scopes, s) {
				scopes = append(scopes, s)
				missing = true
			}
		}

		if missing {
			row.Scopes = join.Space(scopes...)
			errors.PanicOnError(d.Save(&row).Error)
		}
	}
}
