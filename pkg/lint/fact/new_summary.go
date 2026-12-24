package fact

func NewSummary() *Summary {
	return &Summary{
		Arranging:      make(map[string][]Condition),
		Delegates:      make(map[string][]string),
		Disposes:       make(map[string][]int),
		Forwards:       make(map[string][]Forward),
		InertIf:        make(map[string][]string),
		Releases:       make(map[string][]Release),
		SpentDelegates: make(map[string][]string),
		LendDelegates:  make(map[string][]string),
		Wraps:          make(map[string][]Forward),
	}
}
