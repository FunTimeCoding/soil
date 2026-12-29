package squad_fight

import "time"

func New(
	filename string,
	start time.Time,
	duration time.Duration,
) *Fight {
	return &Fight{
		Filename: filename,
		Start:    start,
		End:      start.Add(duration),
		People:   map[string]bool{},
		Leaders:  map[string]string{},
	}
}
