package actor

type Actor struct {
	Kind       string `gorm:"column:actor_kind;not null;default:''" json:"actor_kind"`
	Identifier string `gorm:"column:actor;not null;default:''" json:"actor"`
}
