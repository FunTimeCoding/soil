package store

import (
	"gorm.io/gorm/clause"
	"time"
)

func (s *Store) markUsed(row any) (bool, error) {
	r := s.mapper.Clauses(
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
