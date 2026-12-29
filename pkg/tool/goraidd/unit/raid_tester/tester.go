package raid_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/goraidd/types/squad_fight"
	"time"
)

type Tester struct {
	Fights    []*squad_fight.Fight
	Character string
	time      time.Time
}
