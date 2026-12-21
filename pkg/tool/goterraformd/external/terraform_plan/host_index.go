package terraform_plan

type hostIndex struct {
	resources map[string]*Resource
	scope     map[string]string
	calls     map[string]*Call
	parents   map[string]string
	outputs   map[string]map[string]*Output
	values    map[string][]map[string]any
	attribute map[string]string
}
