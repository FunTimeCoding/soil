package reshape

import (
	openapiConstant "github.com/funtimecoding/soil/pkg/openapi/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetbox/constant"
	"slices"
	"strings"
)

func fixObject(object map[string]any) {
	properties, okay := object[openapiConstant.PropertiesKey].(map[string]any)

	if !okay {
		return
	}

	optional := slices.Clone(constant.OptionalFields)

	for name, p := range properties {
		property, isObject := p.(map[string]any)

		if !isObject {
			continue
		}

		dropNullChoice(property)
		collapseTextChoice(property)
		collapseReferenceChoice(property)

		if items, has := property[openapiConstant.ItemsKey].(map[string]any); has {
			collapseReferenceChoice(items)
		}

		if slices.Contains(constant.NullableFields, name) {
			property[openapiConstant.NullableKey] = true
		}

		if property[openapiConstant.NullableKey] == true ||
			strings.HasSuffix(name, constant.CountSuffix) {
			optional = append(optional, name)
		}

		if slices.Contains(constant.BinaryFields, name) &&
			property[openapiConstant.FormatKey] == openapiConstant.BinaryFormat {
			delete(property, openapiConstant.NullableKey)
		}
	}

	if required, has := object[openapiConstant.RequiredKey].([]any); has {
		object[openapiConstant.RequiredKey] = slices.DeleteFunc(
			required,
			func(r any) bool {
				name, _ := r.(string)

				return slices.Contains(optional, name)
			},
		)
	}
}
