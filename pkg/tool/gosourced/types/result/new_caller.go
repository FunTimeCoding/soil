package result

func NewCaller(
	kind string,
	packagePath string,
	function string,
	count int,
) *Caller {
	return &Caller{
		Kind:     kind,
		Package:  packagePath,
		Function: function,
		Count:    count,
	}
}
