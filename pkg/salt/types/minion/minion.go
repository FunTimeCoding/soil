package minion

type Minion struct {
	Master          string
	Identifier      string
	Grains          map[string]any
	Collected       []string
	Pillar          map[string]any
	PillarCollected []string
}
