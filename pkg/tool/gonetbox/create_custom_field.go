package gonetbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/terminal"
	gonetboxdConstant "github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
	"github.com/spf13/cobra"
)

func createCustomField(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	var choiceSet string
	var label string
	var kind string
	var objects []string
	result := &cobra.Command{
		Use:   "create-custom-field [name]",
		Short: "Create a custom field - multiselect from a choice set, or text - on devices, virtual machines or services",
		Args:  cobra.ExactArgs(1),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			body := client.CreateCustomFieldRequest{Name: arguments[0]}

			if label != "" {
				body.Label = &label
			}

			if kind != "" {
				body.Kind = &kind
			}

			if len(objects) > 0 {
				body.ObjectTypes = &objects
			}

			if choiceSet != "" {
				body.ChoiceSet = &choiceSet
			}

			t.EmitValue(c.CreateCustomField(context.Background(), body))
		},
	}
	result.Flags().StringVar(
		&kind,
		"kind",
		"",
		"multiselect (the default) or text",
	)
	result.Flags().StringArrayVar(
		&objects,
		"object-type",
		nil,
		"device, machine or service, repeated for several (default device and machine)",
	)
	result.Flags().StringVar(
		&choiceSet,
		"choice-set",
		"",
		"choice set a multiselect field selects from",
	)
	result.Flags().StringVar(
		&label,
		gonetboxdConstant.Label,
		"",
		"display label",
	)

	return result
}
