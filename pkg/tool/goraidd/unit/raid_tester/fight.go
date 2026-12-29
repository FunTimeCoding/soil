package raid_tester

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/types/squad_fight"
	"strings"
	"time"
)

func (o *Tester) Fight(
	count int,
	leader string,
	people string,
) {
	for range count {
		f := squad_fight.New(
			fmt.Sprintf("%s.zevtc", o.time.Format("20060102-150405")),
			o.time,
			time.Minute,
		)

		for _, p := range people {
			f.Add(string(p), string(p), false)
		}

		if leader != "" {
			character := o.Character

			if character == "" {
				character = join.Empty(strings.ToUpper(leader[:1]), leader[1:])
			}

			f.Add(leader, character, true)
		}

		o.Fights = append(o.Fights, f)
		o.time = o.time.Add(3 * time.Minute)
	}
}
