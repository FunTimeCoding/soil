package request

func NewFilterOptions(include *FieldNames) *FilterOptions {
	return &FilterOptions{Include: include}
}
