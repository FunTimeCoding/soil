package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/bookmark"
	"github.com/funtimecoding/soil/pkg/netbox/choice_set"
	"github.com/funtimecoding/soil/pkg/netbox/configuration_assignment"
	"github.com/funtimecoding/soil/pkg/netbox/configuration_context"
	"github.com/funtimecoding/soil/pkg/netbox/configuration_template"
	"github.com/funtimecoding/soil/pkg/netbox/custom_field"
	"github.com/funtimecoding/soil/pkg/netbox/custom_link"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/export_template"
	"github.com/funtimecoding/soil/pkg/netbox/notification_group"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
)

type CustomizationClient interface {
	AddChoiceSetChoice(
		x context.Context,
		name string,
		choice string,
	) (*choice_set.Set, error)
	Bookmarks(x context.Context) ([]*bookmark.Bookmark, error)
	ChoiceSet(
		x context.Context,
		n string,
	) (*choice_set.Set, error)
	ChoiceSets(x context.Context) ([]*choice_set.Set, error)
	CreateChoiceSet(
		x context.Context,
		name string,
		choices []string,
	) (*choice_set.Set, error)
	CreateSelectionField(
		x context.Context,
		name string,
		label string,
		choiceSet string,
		objectTypes []string,
	) (*custom_field.Field, error)
	CreateTextField(
		x context.Context,
		name string,
		label string,
		objectTypes []string,
	) (*custom_field.Field, error)
	CustomFields(x context.Context) ([]*custom_field.Field, error)
	DeleteChoiceSet(
		x context.Context,
		name string,
	) error
	DeleteCustomField(
		x context.Context,
		name string,
	) error
	RemoveChoiceSetChoice(
		x context.Context,
		name string,
		choice string,
	) (*choice_set.Set, error)
	SetChoiceSetChoices(
		x context.Context,
		name string,
		choices []string,
	) (*choice_set.Set, error)
	SetDeviceCustomFields(
		x context.Context,
		name string,
		fields map[string]any,
	) (*device.Device, error)
	SetVirtualMachineCustomFields(
		x context.Context,
		name string,
		fields map[string]any,
	) (*virtual_machine.Machine, error)
	SetDeviceLocalContext(
		x context.Context,
		name string,
		payload map[string]any,
	) (*device.Device, error)
	SetVirtualMachineLocalContext(
		x context.Context,
		name string,
		payload map[string]any,
	) (*virtual_machine.Machine, error)
	ConfigurationContext(
		x context.Context,
		n string,
	) (*configuration_context.Context, error)
	ConfigurationContexts(x context.Context) ([]*configuration_context.Context, error)
	CreateConfigurationContext(
		x context.Context,
		name string,
		weight int32,
		payload map[string]any,
		a *configuration_assignment.Assignment,
	) (*configuration_context.Context, error)
	DeleteConfigurationContext(
		x context.Context,
		name string,
	) error
	SetConfigurationContextAssignment(
		x context.Context,
		name string,
		a *configuration_assignment.Assignment,
	) (*configuration_context.Context, error)
	SetConfigurationContextPayload(
		x context.Context,
		name string,
		payload map[string]any,
	) (*configuration_context.Context, error)
	SetConfigurationContextWeight(
		x context.Context,
		name string,
		weight int32,
	) (*configuration_context.Context, error)
	ConfigurationTemplates(x context.Context) ([]*configuration_template.Template, error)
	CustomField(
		x context.Context,
		n string,
	) (*custom_field.Field, error)
	CustomLinks(x context.Context) ([]*custom_link.Link, error)
	ExportTemplates(x context.Context) ([]*export_template.Template, error)
	MustBookmarks(x context.Context) []*bookmark.Bookmark
	MustChoiceSets(x context.Context) []*choice_set.Set
	MustConfigurationContexts(x context.Context) []*configuration_context.Context
	MustConfigurationTemplates(x context.Context) []*configuration_template.Template
	MustCustomFields(x context.Context) []*custom_field.Field
	MustCustomLinks(x context.Context) []*custom_link.Link
	MustExportTemplates(x context.Context) []*export_template.Template
	MustNotificationGroups(x context.Context) []*notification_group.Group
	NotificationGroups(x context.Context) ([]*notification_group.Group, error)
}
