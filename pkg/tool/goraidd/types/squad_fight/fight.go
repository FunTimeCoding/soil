package squad_fight

import "time"

type Fight struct {
	Filename string
	Start    time.Time
	End      time.Time
	People   map[string]bool
	Leaders  map[string]string
}
