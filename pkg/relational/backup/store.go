package backup

import "time"

type Store struct {
	directory string
	extension string
	keep      time.Duration
}
