package screen

import "sync"

type Screen struct {
	mutex   sync.Mutex
	changed *sync.Cond
	rows    int
	columns int
	cells   [][]rune
	drawn   []bool
	row     int
	column  int
	pending []byte
}
