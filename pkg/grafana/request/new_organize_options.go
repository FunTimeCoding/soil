package request

func NewOrganizeOptions() *OrganizeOptions {
	return &OrganizeOptions{
		Index:  map[string]int{},
		Rename: map[string]string{},
	}
}
