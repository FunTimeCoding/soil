package store

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/label"
	"gorm.io/gorm"
)

func labelValues(
	d *gorm.DB,
	sessionIdentifier string,
	key string,
) ([]string, error) {
	var result []string

	return result, d.Model(label.Stub()).Where(
		"session_identifier = ? AND key = ?",
		sessionIdentifier,
		key,
	).Order(constant.Value).Pluck(constant.Value, &result).Error
}
