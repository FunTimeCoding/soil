package constant

const FixtureParsedQuery = `{"status": "success", "data": {
	"type": "binaryExpr",
	"lhs": {
		"type": "call",
		"func": {"name": "rate"},
		"args": [{"type": "matrixSelector", "name": "charlie_total", "range": 300000}]
	},
	"rhs": {"type": "binaryExpr",
		"lhs": {"type": "vectorSelector", "name": "bravo_total", "matchers": [
			{"name": "job", "type": "=", "value": "delta"},
			{"name": "__name__", "type": "=", "value": "bravo_total"}
		]},
		"rhs": {"type": "binaryExpr",
			"lhs": {"type": "vectorSelector", "name": "alfa"},
			"rhs": {"type": "vectorSelector", "name": "alfa"}
		}
	}
}}`

const FixtureTargetsMetadata = `{"status": "success", "data": [{
	"target": {"job": "alfa", "namespace": "bravo"},
	"metric": "charlie_total",
	"type": "counter",
	"help": "Delta",
	"unit": ""
}]}`

const FixtureSilences = `[{
	"id": "Alfa",
	"status": {"state": "active"},
	"createdBy": "Bravo",
	"comment": "Charlie",
	"startsAt": "2026-01-01T00:00:00Z",
	"endsAt": "2026-01-01T01:00:00Z",
	"updatedAt": "2026-01-01T00:00:00Z",
	"matchers": []
}]`

const FixtureNarrowedSilences = `[{
	"id": "India",
	"status": {"state": "active"},
	"createdBy": "Bravo",
	"comment": "Charlie",
	"startsAt": "2026-01-01T00:00:00Z",
	"endsAt": "2026-01-01T01:00:00Z",
	"updatedAt": "2026-01-01T00:00:00Z",
	"matchers": [
		{"name": "alertname", "value": "Hotel", "isRegex": false, "isEqual": true},
		{"name": "instance", "value": "quebec", "isRegex": false, "isEqual": true}
	]
}]`

const FixtureSuppressedAndUnratedAlerts = `[
	{
		"annotations": {},
		"endsAt": "2026-01-01T02:00:00Z",
		"fingerprint": "alfa",
		"receivers": [{"name": "Charlie"}],
		"startsAt": "2026-01-01T00:00:00Z",
		"status": {"inhibitedBy": [], "silencedBy": ["Delta"], "state": "suppressed"},
		"updatedAt": "2026-01-01T00:00:00Z",
		"labels": {"alertname": "Alfa", "severity": "critical"}
	},
	{
		"annotations": {},
		"endsAt": "2026-01-01T02:00:00Z",
		"fingerprint": "bravo",
		"receivers": [{"name": "Charlie"}],
		"startsAt": "2026-01-01T00:00:00Z",
		"status": {"inhibitedBy": [], "silencedBy": [], "state": "active"},
		"updatedAt": "2026-01-01T00:00:00Z",
		"labels": {"alertname": "Bravo", "severity": "none"}
	}
]`

const FixtureHotelAlerts = `[
	{
		"annotations": {},
		"endsAt": "2026-01-01T02:00:00Z",
		"fingerprint": "juliett",
		"receivers": [{"name": "Charlie"}],
		"startsAt": "2026-01-01T00:00:00Z",
		"status": {"inhibitedBy": [], "silencedBy": ["India"], "state": "suppressed"},
		"updatedAt": "2026-01-01T00:00:00Z",
		"labels": {"alertname": "Hotel", "instance": "quebec", "severity": "warning"}
	},
	{
		"annotations": {},
		"endsAt": "2026-01-01T02:00:00Z",
		"fingerprint": "kilo",
		"receivers": [{"name": "Charlie"}],
		"startsAt": "2026-01-01T00:00:00Z",
		"status": {"inhibitedBy": [], "silencedBy": [], "state": "active"},
		"updatedAt": "2026-01-01T00:00:00Z",
		"labels": {"alertname": "Hotel", "instance": "papa", "severity": "warning"}
	}
]`
