package meter

type Meter struct {
	count int
}

func (m *Meter) Poll() {
	m.count++
}

func Label() string {
	return "meter"
}
