package authority_request

import "time"

type Request struct {
	Identifier       uint      `gorm:"primaryKey;autoIncrement;column:identifier"`
	Name             string    `gorm:"uniqueIndex;column:name"`
	CommonName       string    `gorm:"column:common_name"`
	Text             string    `gorm:"column:request"`
	VaultKey         string    `gorm:"column:vault_key"`
	PermittedDomain  []string  `gorm:"serializer:json;column:permitted_domain"`
	PermittedAddress []string  `gorm:"serializer:json;column:permitted_address"`
	PermittedKind    []string  `gorm:"serializer:json;column:permitted_kind"`
	ValidYear        int       `gorm:"column:valid_year"`
	Created          time.Time `gorm:"column:requested_at"`
}
