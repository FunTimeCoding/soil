package constant

const FixtureServiceRecord = `{
  "id": 4,
  "url": "https://netbox.example.org/api/ipam/services/4/",
  "display": "delta",
  "parent_object_type": "dcim.device",
  "parent_object_id": 3,
  "parent": {"id": 3, "name": "alfa"},
  "name": "delta",
  "protocol": {"value": "tcp", "label": "TCP"},
  "ports": [8080],
  "ipaddresses": [
    {
      "id": 7,
      "url": "https://netbox.example.org/api/ipam/ip-addresses/7/",
      "display": "192.0.2.7/32",
      "family": {"value": 4, "label": "IPv4"},
      "address": "192.0.2.7/32",
      "nat_outside": [],
      "description": ""
    }
  ],
  "description": "",
  "custom_fields": {"dns_name_override": "delta.example.org"}
}`

const FixtureMacList = `{
  "count": 1,
  "results": [
    {
      "id": 2602,
      "url": "http://example/api/dcim/mac-addresses/2602/",
      "display": "02:00:00:00:00:01",
      "mac_address": "02:00:00:00:00:01",
      "is_primary": false
    }
  ]
}`

const FixtureMacRecord = `{
  "id": 2602,
  "url": "http://example/api/dcim/mac-addresses/2602/",
  "display": "02:00:00:00:00:01",
  "mac_address": "02:00:00:00:00:01",
  "assigned_object_type": "virtualization.vminterface",
  "assigned_object_id": 1,
  "is_primary": false
}`

const FixtureAssignedMacList = `{
  "count": 1,
  "results": [
    {
      "id": 2602,
      "url": "http://example/api/dcim/mac-addresses/2602/",
      "display": "02:00:00:00:00:01",
      "mac_address": "02:00:00:00:00:01",
      "assigned_object_type": "dcim.interface",
      "assigned_object_id": 8,
      "assigned_object": {
        "id": 8,
        "url": "http://example/api/dcim/interfaces/8/",
        "display": "lima",
        "device": {
          "id": 3,
          "url": "http://example/api/dcim/devices/3/",
          "display": "bravo",
          "name": "bravo"
        },
        "name": "lima",
        "_occupied": false
      },
      "is_primary": false
    }
  ]
}`

const FixtureTagList = `{
  "count": 2,
  "next": null,
  "results": [
    {
      "id": 11,
      "url": "http://example/api/extras/tags/11/",
      "display": "golf",
      "name": "golf",
      "slug": "golf"
    },
    {
      "id": 12,
      "url": "http://example/api/extras/tags/12/",
      "display": "hotel",
      "name": "hotel",
      "slug": "hotel"
    }
  ]
}`

const FixtureMacPairList = `{
  "count": 2,
  "results": [
    {
      "id": 2601,
      "url": "http://example/api/dcim/mac-addresses/2601/",
      "display": "02:00:00:00:00:0a",
      "mac_address": "02:00:00:00:00:0a",
      "is_primary": false
    },
    {
      "id": 2602,
      "url": "http://example/api/dcim/mac-addresses/2602/",
      "display": "02:00:00:00:00:01",
      "mac_address": "02:00:00:00:00:01",
      "is_primary": false
    }
  ]
}`

const FixtureOtherMacPairList = `{
  "count": 2,
  "results": [
    {
      "id": 2601,
      "url": "http://example/api/dcim/mac-addresses/2601/",
      "display": "02:00:00:00:00:0a",
      "mac_address": "02:00:00:00:00:0a",
      "is_primary": false
    },
    {
      "id": 2603,
      "url": "http://example/api/dcim/mac-addresses/2603/",
      "display": "02:00:00:00:00:0b",
      "mac_address": "02:00:00:00:00:0b",
      "is_primary": false
    }
  ]
}`

const FixtureVirtualInterfaceList = `{
  "count": 1,
  "results": [
    {
      "id": 1,
      "url": "http://example/api/virtualization/interfaces/1/",
      "display": "ens3",
      "name": "ens3",
      "virtual_machine": {
        "id": 2,
        "url": "http://example/api/virtualization/virtual-machines/2/",
        "display": "alfa",
        "name": "alfa"
      },
      "count_ipaddresses": 0,
      "count_fhrp_groups": 0
    }
  ]
}`

const FixtureConfigurationContext = `{
  "id": 1,
  "url": "http://example/api/extras/config-contexts/1/",
  "display": "alfa",
  "name": "alfa",
  "data_path": "",
  "data_file": null,
  "weight": 1000,
  "is_active": true,
  "data": {"bravo": "charlie"}
}`

const FixtureConfigurationContextList = `{
  "count": 1,
  "results": [
    {
      "id": 1,
      "url": "http://example/api/extras/config-contexts/1/",
      "display": "alfa",
      "name": "alfa",
      "data_path": "",
      "data_file": null,
      "weight": 1000,
      "is_active": true,
      "data": {"bravo": "charlie"}
    }
  ]
}`

const FixtureChoiceSet = `{
  "id": 1,
  "url": "http://example/api/extras/custom-field-choice-sets/1/",
  "display": "alfa",
  "name": "alfa",
  "description": "",
  "extra_choices": [["bravo", "bravo"], ["charlie", "charlie"]]
}`

const FixtureChoiceSetList = `{
  "count": 1,
  "results": [
    {
      "id": 1,
      "url": "http://example/api/extras/custom-field-choice-sets/1/",
      "display": "alfa",
      "name": "alfa",
      "description": "",
      "extra_choices": [["bravo", "bravo"], ["charlie", "charlie"]]
    }
  ]
}`

const FixtureCustomField = `{
  "id": 2,
  "url": "http://example/api/extras/custom-fields/2/",
  "display": "delta",
  "name": "delta",
  "label": "",
  "type": {"value": "multiselect", "label": "Multiple selection"},
  "data_type": "array",
  "status": {"value": "active", "label": "Active"},
  "object_types": ["dcim.device", "virtualization.virtualmachine"],
  "choice_set": {
    "id": 1,
    "url": "http://example/api/extras/custom-field-choice-sets/1/",
    "display": "alfa",
    "name": "alfa"
  }
}`

const FixtureVirtualInterface = `{
  "id": 1,
  "url": "http://example/api/virtualization/interfaces/1/",
  "display": "ens3",
  "name": "ens3",
  "virtual_machine": {
    "id": 2,
    "url": "http://example/api/virtualization/virtual-machines/2/",
    "display": "alfa",
    "name": "alfa"
  },
  "count_ipaddresses": 0,
  "count_fhrp_groups": 0
}`

const FixtureDevice = `{
  "id": 3,
  "url": "http://example/api/dcim/devices/3/",
  "display": "bravo",
  "name": "bravo",
  "description": "",
  "device_type": {
    "id": 1,
    "url": "http://example/api/dcim/device-types/1/",
    "display": "charlie",
    "manufacturer": {
      "id": 1,
      "url": "http://example/api/dcim/manufacturers/1/",
      "display": "delta",
      "name": "delta",
      "slug": "delta"
    },
    "model": "charlie",
    "slug": "charlie"
  },
  "role": {
    "id": 1,
    "url": "http://example/api/dcim/device-roles/1/",
    "display": "echo",
    "name": "echo",
    "slug": "echo",
    "_depth": 0
  },
  "site": {
    "id": 1,
    "url": "http://example/api/dcim/sites/1/",
    "display": "foxtrot",
    "name": "foxtrot",
    "slug": "foxtrot"
  },
  "local_context_data": {"golf": "hotel"},
  "console_port_count": 0,
  "console_server_port_count": 0,
  "power_port_count": 0,
  "power_outlet_count": 0,
  "front_port_count": 0,
  "rear_port_count": 0,
  "device_bay_count": 0,
  "module_bay_count": 0,
  "inventory_item_count": 0
}`

const FixtureDeviceList = `{
  "count": 1,
  "results": [
    {
      "id": 3,
      "url": "http://example/api/dcim/devices/3/",
      "display": "bravo",
      "name": "bravo",
      "description": "",
      "device_type": {
        "id": 1,
        "url": "http://example/api/dcim/device-types/1/",
        "display": "charlie",
        "manufacturer": {
          "id": 1,
          "url": "http://example/api/dcim/manufacturers/1/",
          "display": "delta",
          "name": "delta",
          "slug": "delta"
        },
        "model": "charlie",
        "slug": "charlie"
      },
      "role": {
        "id": 1,
        "url": "http://example/api/dcim/device-roles/1/",
        "display": "echo",
        "name": "echo",
        "slug": "echo",
        "_depth": 0
      },
      "site": {
        "id": 1,
        "url": "http://example/api/dcim/sites/1/",
        "display": "foxtrot",
        "name": "foxtrot",
        "slug": "foxtrot"
      },
      "local_context_data": {"golf": "hotel"},
      "console_port_count": 0,
      "console_server_port_count": 0,
      "power_port_count": 0,
      "power_outlet_count": 0,
      "front_port_count": 0,
      "rear_port_count": 0,
      "device_bay_count": 0,
      "module_bay_count": 0,
      "inventory_item_count": 0
    }
  ]
}`

const FixtureVirtualMachine = `{
  "id": 2,
  "url": "http://example/api/virtualization/virtual-machines/2/",
  "display": "alfa",
  "name": "alfa",
  "local_context_data": {"golf": "hotel"},
  "virtual_disk_count": 0
}`

const FixturePowerOutlet = `{
  "id": 5,
  "url": "http://example/api/dcim/power-outlets/5/",
  "display": "india",
  "device": {
    "id": 3,
    "url": "http://example/api/dcim/devices/3/",
    "display": "bravo",
    "name": "bravo"
  },
  "name": "india",
  "link_peers": [],
  "connected_endpoints_reachable": false,
  "_occupied": false
}`

const FixturePowerOutletList = `{
  "count": 1,
  "results": [
    {
      "id": 5,
      "url": "http://example/api/dcim/power-outlets/5/",
      "display": "india",
      "device": {
        "id": 3,
        "url": "http://example/api/dcim/devices/3/",
        "display": "bravo",
        "name": "bravo"
      },
      "name": "india",
      "link_peers": [
        {
          "id": 6,
          "url": "http://example/api/dcim/power-ports/6/",
          "display": "juliett",
          "device": {
            "id": 4,
            "url": "http://example/api/dcim/devices/4/",
            "display": "kilo",
            "name": "kilo"
          },
          "name": "juliett"
        }
      ],
      "link_peers_type": "dcim.powerport",
      "connected_endpoints_reachable": true,
      "_occupied": true
    }
  ]
}`

const FixturePowerPort = `{
  "id": 6,
  "url": "http://example/api/dcim/power-ports/6/",
  "display": "juliett",
  "device": {
    "id": 4,
    "url": "http://example/api/dcim/devices/4/",
    "display": "kilo",
    "name": "kilo"
  },
  "name": "juliett",
  "link_peers": [],
  "connected_endpoints_reachable": false,
  "_occupied": false
}`

const FixtureInterface = `{
  "id": 8,
  "url": "http://example/api/dcim/interfaces/8/",
  "display": "lima",
  "device": {
    "id": 3,
    "url": "http://example/api/dcim/devices/3/",
    "display": "bravo",
    "name": "bravo"
  },
  "name": "lima",
  "type": {"value": "1000base-t", "label": "1000BASE-T (1GE)"},
  "poe_mode": {"value": "pd", "label": "PD"},
  "poe_type": {"value": "type1-ieee802.3af", "label": "802.3af (Type 1)"},
  "link_peers": [],
  "connected_endpoints_reachable": false,
  "count_ipaddresses": 0,
  "count_fhrp_groups": 0,
  "bridge_interfaces": [],
  "_occupied": false
}`

const FixtureInterfaceList = `{
  "count": 1,
  "results": [
    {
      "id": 8,
      "url": "http://example/api/dcim/interfaces/8/",
      "display": "lima",
      "device": {
        "id": 3,
        "url": "http://example/api/dcim/devices/3/",
        "display": "bravo",
        "name": "bravo"
      },
      "name": "lima",
      "type": {"value": "1000base-t", "label": "1000BASE-T (1GE)"},
      "poe_mode": {"value": "pd", "label": "PD"},
      "poe_type": {"value": "type1-ieee802.3af", "label": "802.3af (Type 1)"},
      "link_peers": [],
      "connected_endpoints_reachable": false,
      "count_ipaddresses": 0,
      "count_fhrp_groups": 0,
      "bridge_interfaces": [],
      "_occupied": false
    }
  ]
}`

const FixtureDeviceTypeList = `{
  "count": 1,
  "results": [
    {
      "id": 9,
      "url": "http://example/api/dcim/device-types/9/",
      "display": "november",
      "manufacturer": {
        "id": 1,
        "url": "http://example/api/dcim/manufacturers/1/",
        "display": "delta",
        "name": "delta",
        "slug": "delta"
      },
      "model": "november",
      "slug": "november",
      "console_port_template_count": 0,
      "console_server_port_template_count": 0,
      "power_port_template_count": 0,
      "power_outlet_template_count": 0,
      "interface_template_count": 0,
      "front_port_template_count": 0,
      "rear_port_template_count": 0,
      "device_bay_template_count": 0,
      "module_bay_template_count": 0,
      "inventory_item_template_count": 0
    }
  ]
}`

const (
	FixturePagedNextFormat = "http://example/api/dcim/device-roles/?limit=1&offset=%d"
	FixturePagedRowLocator = "http://example/api/dcim/device-roles/1/"
)

const FixtureDeviceRoleList = `{
  "count": 1,
  "results": [
    {
      "id": 10,
      "url": "http://example/api/dcim/device-roles/10/",
      "display": "oscar",
      "name": "oscar",
      "slug": "oscar",
      "_depth": 0
    }
  ]
}`

const FixtureDeviceRole = `{
  "id": 10,
  "url": "http://example/api/dcim/device-roles/10/",
  "display": "Quebec Romeo",
  "name": "Quebec Romeo",
  "slug": "quebec-romeo",
  "_depth": 0
}`

const FixtureSiteList = `{
  "count": 1,
  "results": [
    {
      "id": 11,
      "url": "http://example/api/dcim/sites/11/",
      "display": "papa",
      "name": "papa",
      "slug": "papa"
    }
  ]
}`

const FixtureCable = `{
  "id": 7,
  "url": "http://example/api/dcim/cables/7/",
  "display": "#7"
}`

const FixtureVirtualMachineList = `{
  "count": 1,
  "results": [
    {
      "id": 2,
      "url": "http://example/api/virtualization/virtual-machines/2/",
      "display": "alfa",
      "name": "alfa",
      "local_context_data": {"golf": "hotel"},
      "virtual_disk_count": 0
    }
  ]
}`

const FixturePrefixList = `{"count":3,"next":null,"previous":null,"results":[
{"id":1,"url":"http://example/api/ipam/prefixes/1/","display":"10.0.0.0/24",
 "family":{"value":4,"label":"IPv4"},"prefix":"10.0.0.0/24","_depth":0,
 "children":0,"description":"Alfa"},
{"id":2,"url":"http://example/api/ipam/prefixes/2/","display":"10.0.1.0/24",
 "family":{"value":4,"label":"IPv4"},"prefix":"10.0.1.0/24","_depth":0,
 "children":0,"description":"Bravo"},
{"id":3,"url":"http://example/api/ipam/prefixes/3/","display":"10.0.2.0/24",
 "family":{"value":4,"label":"IPv4"},"prefix":"10.0.2.0/24","_depth":0,
 "children":0,"description":"Bravo"}]}`
