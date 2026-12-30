package manual_transaction

import "gorm.io/gorm"

func New(m *gorm.DB) (*Transaction, error) {
	t := m.Begin()

	if t.Error != nil {
		return nil, t.Error
	}

	return &Transaction{database: t}, nil
}
