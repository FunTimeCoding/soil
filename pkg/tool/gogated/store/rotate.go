package store

import (
	"authelia.com/provider/oauth2"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/access_token"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/refresh_token"
	"gorm.io/gorm"
)

func rotate(
	t *gorm.DB,
	requestIdentifier string,
	signature string,
) error {
	r := t.Model(refresh_token.Stub()).
		Where("signature = ? AND active = ?", signature, true).
		Update("active", false)

	if r.Error != nil {
		return r.Error
	}

	if r.RowsAffected == 0 {
		return oauth2.ErrInactiveToken
	}

	if e := t.Model(refresh_token.Stub()).
		Where("request_identifier = ?", requestIdentifier).
		Update("active", false).Error; e != nil {
		return e
	}

	return t.Model(access_token.Stub()).
		Where("request_identifier = ?", requestIdentifier).
		Update("active", false).Error
}
