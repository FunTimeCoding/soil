package dependency

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/model/attribution"

type Dependency struct {
	Identifier              uint   `gorm:"primaryKey;column:identifier"`
	Job                     string `gorm:"column:job"`
	Peer                    string `gorm:"column:peer"`
	Target                  string `gorm:"column:target"`
	Resting                 bool   `gorm:"column:resting"`
	attribution.Attribution `gorm:"embedded"`
}
