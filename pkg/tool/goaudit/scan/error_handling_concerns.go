package scan

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan/open_api"
	"github.com/funtimecoding/soil/pkg/vfs"
	"go.yaml.in/yaml/v4"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
)

func errorHandlingConcerns(
	v fs.FS,
	path string,
	suppress map[string][]string,
) []*concern.Concern {
	file := filepath.Join(
		path,
		constant.GeneratedDirectory,
		constant.ServerDirectory,
		"openapi.yaml",
	)

	if !vfs.Exists(v, file) {
		return nil
	}

	var spec open_api.ErrorSpec

	if yaml.Unmarshal(vfs.Read(v, file), &spec) != nil {
		return nil
	}

	var result []*concern.Concern
	referencesError := false
	referencesErrorResponse := false

	for _, methods := range spec.Paths {
		for _, op := range methods {
			for code, response := range op.Responses {
				if strings.HasPrefix(code, "2") {
					continue
				}

				if response.Reference != "" {
					result = append(
						result,
						concern.NewPackage(
							constant.ResponseReferenceKey,
							fmt.Sprintf(
								"%s %s: uses components/responses ref (should be inlined)",
								op.OperationIdentifier,
								code,
							),
							path,
						),
					)

					continue
				}

				r := schemaReference(response)

				if r != "" {
					if r == "Error" {
						referencesError = true
					}

					if r == "ErrorResponse" {
						referencesErrorResponse = true
					}
				}

				if r == "" {
					result = append(
						result,
						concern.NewPackage(
							constant.BodylessErrorKey,
							fmt.Sprintf(
								"%s %s: bodyless %s response",
								op.OperationIdentifier,
								code,
								response.Description,
							),
							path,
						),
					)

					continue
				}

				captured, uncaptured := statusCapture(code)

				if captured && !uncaptured && r == "Error" {
					result = append(
						result,
						concern.NewPackage(
							constant.ErrorOnCapturedStatusKey,
							fmt.Sprintf(
								"%s: %s references Error, but every answer with that status is captured (expected ErrorResponse)",
								op.OperationIdentifier,
								code,
							),
							path,
						),
					)
				}

				if !captured && r == "ErrorResponse" {
					if isSuppressed(
						suppress,
						op.OperationIdentifier,
						constant.ErrorResponseOnUncapturedStatusKey,
					) {
						continue
					}

					result = append(
						result,
						concern.NewPackage(
							constant.ErrorResponseOnUncapturedStatusKey,
							fmt.Sprintf(
								"%s: %s references ErrorResponse, but no captured answer has that status (expected Error)",
								op.OperationIdentifier,
								code,
							),
							path,
						),
					)
				}
			}
		}
	}

	if referencesError {
		if _, okay := spec.Components.Schemas["Error"]; !okay {
			result = append(
				result,
				concern.NewPackage(
					constant.MissingErrorSchemaKey,
					"endpoints reference Error but schema not defined",
					path,
				),
			)
		}
	}

	if referencesErrorResponse {
		if _, okay := spec.Components.Schemas["ErrorResponse"]; !okay {
			result = append(
				result,
				concern.NewPackage(
					constant.MissingErrorResponseSchemaKey,
					"endpoints reference ErrorResponse but schema not defined",
					path,
				),
			)
		}
	}

	sort.Slice(
		result,
		func(i, j int) bool {
			return result[i].Text < result[j].Text
		},
	)

	return result
}
