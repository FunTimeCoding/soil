package facts

func New() *Facts {
	return &Facts{
		Grains: map[string]map[string]any{},
		Pillar: map[string]map[string]any{},
	}
}
