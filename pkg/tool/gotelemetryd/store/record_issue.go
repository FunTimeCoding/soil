package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/model/error_issue"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (s *Store) RecordIssue(x context.Context, v *error_issue.Issue) error {
	return s.mapper.WithContext(x).Clauses(
		clause.OnConflict{
			Columns: []clause.Column{{Name: constant.GroupKeyColumn}},
			DoUpdates: append(
				clause.AssignmentColumns(
					[]string{
						constant.TitleColumn,
						constant.LevelColumn,
						constant.ServiceColumn,
						constant.LastTimeColumn,
						constant.ReportColumn,
					},
				),
				clause.Assignment{
					Column: clause.Column{Name: constant.CountColumn},
					Value: gorm.Expr(
						"? + 1",
						clause.Column{
							Table: v.TableName(),
							Name:  constant.CountColumn,
						},
					),
				},
			),
		},
	).Create(v).Error
}
