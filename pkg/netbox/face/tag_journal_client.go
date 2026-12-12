package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/journal_entry"
	"github.com/funtimecoding/soil/pkg/netbox/tag"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
)

type TagJournalClient interface {
	AddDeviceJournalEntry(
		x context.Context,
		device string,
		kind string,
		comments string,
	) (*journal_entry.Entry, error)
	AddTag(
		x context.Context,
		deviceName string,
		tag string,
	) (*device.Device, error)
	AddVirtualJournalEntry(
		x context.Context,
		machine string,
		kind string,
		comments string,
	) (*journal_entry.Entry, error)
	AddVirtualTag(
		x context.Context,
		name string,
		tag string,
	) (*virtual_machine.Machine, error)
	CreateTag(
		x context.Context,
		name string,
	) (*tag.Tag, error)
	DeleteJournalEntry(
		x context.Context,
		identifier int64,
	) error
	DeviceJournalEntries(
		x context.Context,
		device string,
		limit int32,
		offset int32,
	) ([]*journal_entry.Entry, error)
	DeviceTagNames(
		x context.Context,
		name string,
	) ([]string, error)
	RemoveTag(
		x context.Context,
		deviceName string,
		tag string,
	) (*device.Device, error)
	RemoveVirtualTag(
		x context.Context,
		name string,
		tag string,
	) (*virtual_machine.Machine, error)
	Tags(x context.Context) ([]*tag.Tag, error)
	UpdateJournalEntry(
		x context.Context,
		identifier int64,
		kind string,
		comments string,
	) (*journal_entry.Entry, error)
	VirtualJournalEntries(
		x context.Context,
		machine string,
		limit int32,
		offset int32,
	) ([]*journal_entry.Entry, error)
	TagDevices(
		x context.Context,
		s string,
	) ([]*device.Device, error)
	MustAddTag(
		x context.Context,
		deviceName string,
		tag string,
	) *device.Device
	MustDeviceTagNames(
		x context.Context,
		name string,
	) []string
	MustTagDevices(
		x context.Context,
		s string,
	) []*device.Device
	MustRemoveTag(
		x context.Context,
		deviceName string,
		tag string,
	) *device.Device
	MustTags(x context.Context) []*tag.Tag
	Tag(
		x context.Context,
		n string,
	) (*tag.Tag, error)
}
