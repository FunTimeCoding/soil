package store

import (
	gw2Constant "github.com/funtimecoding/soil/pkg/gw2/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/constant"
	"gorm.io/gorm"
	"time"
)

func groupable(
	m *gorm.DB,
	since time.Time,
) *gorm.DB {
	return m.
		Where("fights.enriched AND fights.timestamp >= ?", since).
		Where(
			"fights.filename LIKE ?",
			join.Empty("%", gw2Constant.ZippedLogSuffix),
		).
		Where(constant.FreeFight).
		Order("fights.timestamp ASC")
}
