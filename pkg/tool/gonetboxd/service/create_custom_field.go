package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	netboxConstant "github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/custom_field"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
)

func (s *Service) CreateCustomField(
	x context.Context,
	name string,
	label string,
	kind string,
	objects []string,
	choiceSet string,
) (*custom_field.Field, error) {
	types, e := fieldObjects(objects)

	if e != nil {
		return nil, e
	}

	switch kind {
	case "", netboxConstant.MultipleSelection:
		if choiceSet == "" {
			return nil, validation.New(constant.ChoiceSetMissing)
		}
	case netboxConstant.TextField:
		if choiceSet != "" {
			return nil, validation.New(constant.ChoiceSetNotTaken)
		}
	default:
		return nil, validation.New(constant.FieldKindUnknown, kind)
	}

	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*custom_field.Field, error) {
			if kind == netboxConstant.TextField {
				return s.client.CreateTextField(y, name, label, types)
			}

			return s.client.CreateSelectionField(
				y,
				name,
				label,
				choiceSet,
				types,
			)
		},
	)
}
