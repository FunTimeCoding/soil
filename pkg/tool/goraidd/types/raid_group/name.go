package raid_group

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/constant"
	"strings"
	"time"
)

func (g *Group) Name() string {
	day := g.Start().In(time.Local).Format(constant.RaidDayFormat)
	leaders := g.Leaders()

	if len(leaders) == 0 {
		return day
	}

	return fmt.Sprintf("%s, %s", day, strings.Join(leaders, " → "))
}
