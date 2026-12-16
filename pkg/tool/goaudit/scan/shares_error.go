package scan

import "github.com/funtimecoding/soil/pkg/tool/goaudit/constant"

func sharesError(schema map[string]any) bool {
	if schema[constant.GoTypeExtension] != constant.SharedErrorType {
		return false
	}

	i, okay := schema[constant.GoTypeImportExtension].(map[string]any)

	return okay && i[constant.GoTypeImportPath] == constant.SharedErrorPackage
}
