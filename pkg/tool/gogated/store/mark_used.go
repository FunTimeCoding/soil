package store

import (
	"context"
	"gorm.io/gorm/clause"
	"time"
)

func (s *Store) markUsed(x context.Context, row any) (bool, error) {
	r := s.database(x).Clauses(
		clause.OnConflict{
			Columns: []clause.Column{
				{Name: "client_identifier"},
				{Name: "value"},
			},
			DoUpdates: clause.AssignmentColumns([]string{"expire_time"}),
			Where: clause.Where{
				Exprs: []clause.Expression{
					clause.Lt{
						Column: clause.Column{
							Table: clause.CurrentTable,
							Name:  "expire_time",
						},
						Value: time.Now(),
					},
				},
			},
		},
	).Create(row)

	if r.Error != nil {
		return false, r.Error
	}

	return r.RowsAffected > 0, nil
}
