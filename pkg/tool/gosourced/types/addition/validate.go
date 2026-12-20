package addition

import "github.com/funtimecoding/soil/pkg/errors/validation"

func (p *Parameter) Validate() error {
	if p.PackagePath == "" || p.Name == "" {
		return validation.New("every function needs package_path and name")
	}

	if p.Parameter == "" || p.Type == "" || p.Argument == "" {
		return validation.New("%s needs parameter, type and argument", p.Name)
	}

	return nil
}
