package event_line

type Line struct {
	Identifier    uint `gorm:"primaryKey;column:id"`
	RunIdentifier uint `gorm:"index"`
	Sequence      int
	Content       string
}
