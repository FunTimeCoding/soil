package passkey_enrolment

import "time"

type PasskeyEnrolment struct {
	Identifier     string    `gorm:"primaryKey;column:identifier"`
	UserIdentifier string    `gorm:"column:user_identifier"`
	Challenge      string    `gorm:"column:challenge"`
	CreatedAt      time.Time `gorm:"column:created_at"`
}
