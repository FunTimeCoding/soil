package facts

type Facts struct {
	Master          string                    `json:"master"`
	Taken           string                    `json:"taken"`
	Collected       []string                  `json:"collected"`
	Grains          map[string]map[string]any `json:"grains"`
	PillarCollected []string                  `json:"pillar_collected"`
	Pillar          map[string]map[string]any `json:"pillar"`
}
