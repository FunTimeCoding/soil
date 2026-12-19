package constant

const (
	FixtureOldWorkloadTable   = "create table placement (identifier integer primary key, source text, kind text, scope text, name text, place_kind text, place_identifier integer, place_name text, seen_at datetime, package text, version text)"
	FixtureOldWorkloadRow     = "insert into placement (source, kind, scope, name, place_kind, place_identifier, place_name, seen_at) values ('kubernetes', 'service', 'default', 'alfa', 'dcim.device', 7, 'delta', '2026-01-02 03:04:05')"
	FixtureOldWorkloadIndex   = "create unique index placement_attribution on placement (source, kind, scope, name, place_kind, place_identifier)"
	FixtureOldLeaseTable      = "create table sighting (identifier integer primary key, source text, hardware_address text, address text, hostname text, reserved boolean, place_kind text, place_identifier integer, place_name text, seen_at datetime)"
	FixtureOldLeaseRow        = "insert into sighting (source, hardware_address, address, hostname, reserved, place_kind, place_identifier, place_name, seen_at) values ('lease', '00:11:22:33:44:55', '10.0.0.7', 'bravo', false, 'dcim.device', 7, 'delta', '2026-01-02 03:04:05')"
	FixtureOldLeaseIndex      = "create unique index sighting_host on sighting (source, hardware_address)"
	FixtureOldPowerStateTable = "create table presence (identifier integer primary key, state text, since datetime, place_kind text, place_identifier integer, place_name text, seen_at datetime)"
	FixtureOldPowerStateRow   = "insert into presence (state, since, place_kind, place_identifier, place_name, seen_at) values ('asleep', '2026-01-02 03:04:05', 'dcim.device', 7, 'delta', '2026-01-02 03:04:05')"
	FixtureOldPowerStateIndex = "create unique index presence_place on presence (place_kind, place_identifier)"
	FixtureOldDependencyTable = "create table dependency (identifier integer primary key, job text, peer text, host text, resting boolean, place_kind text, place_identifier integer, place_name text, seen_at datetime)"
	FixtureOldDependencyRow   = "insert into dependency (job, peer, host, resting, place_kind, place_identifier, place_name, seen_at) values ('charlie', 'papa', 'echo.internal', false, 'dcim.device', 7, 'delta', '2026-01-02 03:04:05')"
)
