package fact

type Summary struct {
	Arranges       []string               `json:"arranges"`
	Arranging      map[string][]Condition `json:"arranging"`
	Delegates      map[string][]string    `json:"delegates"`
	Disposes       map[string][]int       `json:"disposes"`
	Forwards       map[string][]Forward   `json:"forwards"`
	Releases       map[string][]Release   `json:"releases"`
	Inert          []string               `json:"inert"`
	InertIf        map[string][]string    `json:"inert_if"`
	Shared         []string               `json:"shared"`
	Lends          []string               `json:"lends"`
	Self           []string               `json:"self"`
	Spent          []string               `json:"spent"`
	SpentDelegates map[string][]string    `json:"spent_delegates"`
	LendDelegates  map[string][]string    `json:"lend_delegates"`
	Wraps          map[string][]Forward   `json:"wraps"`
}
