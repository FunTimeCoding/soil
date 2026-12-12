package argument

type CreateCustomField struct {
	Name        string   `json:"name"`
	Kind        string   `json:"kind"`
	ObjectTypes []string `json:"object_types"`
	ChoiceSet   string   `json:"choice_set"`
	Label       string   `json:"label"`
}
