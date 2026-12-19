package passkey

import "time"

type Passkey struct {
	Identifier         string    `gorm:"primaryKey;column:identifier"`
	Domain             string    `gorm:"column:domain"`
	UserIdentifier     string    `gorm:"index;column:user_identifier"`
	Name               string    `gorm:"column:name"`
	PublicKey          []byte    `gorm:"column:public_key"`
	AttestationType    string    `gorm:"column:attestation_type"`
	AttestationFormat  string    `gorm:"column:attestation_format"`
	Transport          string    `gorm:"column:transport"`
	UserPresent        bool      `gorm:"column:user_present"`
	UserVerified       bool      `gorm:"column:user_verified"`
	BackupEligible     bool      `gorm:"column:backup_eligible"`
	BackupState        bool      `gorm:"column:backup_state"`
	AuthenticatorModel []byte    `gorm:"column:authenticator_model"`
	SignCount          uint32    `gorm:"column:sign_count"`
	CloneWarning       bool      `gorm:"column:clone_warning"`
	Attachment         string    `gorm:"column:attachment"`
	Discoverable       *bool     `gorm:"column:discoverable"`
	CreateTime         time.Time `gorm:"column:create_time;autoCreateTime"`
	LastUseTime        time.Time `gorm:"column:last_use_time"`
}
