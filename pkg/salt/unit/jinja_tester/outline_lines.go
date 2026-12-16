package jinja_tester

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
	"strings"
)

func outlineLines(
	nodes []*node.Node,
	indent string,
) []string {
	result := []string{}
	inner := fmt.Sprintf("%s  ", indent)

	for _, n := range nodes {
		switch n.Kind {
		case constant.NodeKindOutput:
			result = append(result, outlineLines(n.Body, indent)...)
		case constant.NodeKindText:
			result = append(result, fmt.Sprintf("%stext %q", indent, n.Text))
		case constant.NodeKindPrint:
			result = append(
				result,
				fmt.Sprintf("%sprint %s", indent, shape(n.Expression)),
			)
		case constant.NodeKindConditional:
			result = append(
				result,
				fmt.Sprintf("%sif %s", indent, shape(n.Condition)),
			)
			result = append(result, outlineLines(n.Body, inner)...)

			for _, a := range n.Alternatives {
				result = append(
					result,
					fmt.Sprintf("%selif %s", indent, shape(a.Condition)),
				)
				result = append(result, outlineLines(a.Body, inner)...)
			}

			result = append(result, otherwise(n, indent, inner)...)
		case constant.NodeKindLoop:
			line := fmt.Sprintf(
				"%sfor %s in %s",
				indent,
				shape(n.Target),
				shape(n.Expression),
			)

			if n.Condition != nil {
				line = fmt.Sprintf("%s if %s", line, shape(n.Condition))
			}

			result = append(result, line)
			result = append(result, outlineLines(n.Body, inner)...)
			result = append(result, otherwise(n, indent, inner)...)
		case constant.NodeKindAssignment:
			result = append(
				result,
				fmt.Sprintf(
					"%sset %s = %s",
					indent,
					shape(n.Target),
					shape(n.Expression),
				),
			)
		case constant.NodeKindMacro:
			result = append(
				result,
				fmt.Sprintf(
					"%smacro %s(%s) defaults (%s)",
					indent,
					n.Name,
					strings.Join(shapes(n.Arguments), ", "),
					strings.Join(shapes(n.Defaults), ", "),
				),
			)
			result = append(result, outlineLines(n.Body, inner)...)
		case constant.NodeKindInclude:
			result = append(
				result,
				fmt.Sprintf(
					"%sinclude %s missing=%t context=%t",
					indent,
					shape(n.Expression),
					n.IgnoreMissing,
					n.Context,
				),
			)
		case constant.NodeKindImport:
			result = append(
				result,
				fmt.Sprintf(
					"%simport %s as %s context=%t",
					indent,
					shape(n.Expression),
					n.Name,
					n.Context,
				),
			)
		case constant.NodeKindSaltImport:
			result = append(
				result,
				fmt.Sprintf(
					"%simport_%s %s as %s",
					indent,
					n.Converter,
					shape(n.Expression),
					n.Name,
				),
			)
		case constant.NodeKindSelectiveImport:
			result = append(
				result,
				fmt.Sprintf(
					"%sfrom %s import %s context=%t",
					indent,
					shape(n.Expression),
					importedNames(n),
					n.Context,
				),
			)
		case constant.NodeKindExpressionStatement:
			result = append(
				result,
				fmt.Sprintf("%sdo %s", indent, shape(n.Expression)),
			)
		}
	}

	return result
}
