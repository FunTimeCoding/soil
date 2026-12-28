package constant

const (
	FixtureCaptureEnvironment = "GOANSIBLE_CAPTURE"
	FixtureToken              = "alfa-token"
	FixturePlaybook           = "bravo.yaml"
	FixtureArguments          = "arguments"
	FixtureInventory          = "inventory"
	FixtureMarkup             = `all:
    children:
        bravo:
            hosts:
                charlie:
                    ansible_host: 192.168.0.5
`
	FixtureHostCommand = `alfa:
  group: bravo
  module: ansible.builtin.systemd_service
  arguments: name=echo state=restarted
`
	FixtureAdHoc       = "ad-hoc"
	FixtureNoHosts     = "outside"
	FixtureFail        = "fail"
	FixtureCallback    = "callback"
	FixtureAdHocScript = `#!/bin/sh
case "$*" in
*--list-hosts*)
	echo "  hosts (0):"
	[ -e "$GOANSIBLE_CAPTURE/outside" ] && exit 0
	for a in "$@"; do
		case "$a" in
		*:\&*) echo "    ${a#*&}" ;;
		esac
	done
	exit 0
	;;
esac
printf '%s\n' "$@" > "$GOANSIBLE_CAPTURE/ad-hoc"
printf '%s %s\n' "$ANSIBLE_STDOUT_CALLBACK" "$ANSIBLE_LOAD_CALLBACK_PLUGINS" > "$GOANSIBLE_CAPTURE/callback"
host=
for a in "$@"; do
	case "$a" in
	*:\&*) host="${a#*&}" ;;
	esac
done
task='"task":{"id":"echo","name":"ansible.builtin.systemd_service"}'
if [ -e "$GOANSIBLE_CAPTURE/fail" ]; then
	printf '{"_event":"v2_runner_on_failed",%s,"hosts":{"%s":{"rc":2,"stdout":"","stderr":"echo failed","failed":true}}}\n' "$task" "$host"
	exit 2
fi
if [ -n "$host" ]; then
	printf '{"_event":"v2_runner_on_ok",%s,"hosts":{"%s":{"rc":0,"stdout":"echo restarted","stderr":""}}}\n' "$task" "$host"
	exit 0
fi
printf '{"_event":"v2_runner_on_unreachable",%s,"hosts":{"delta":{"unreachable":true,"msg":"delta down"}}}\n' "$task"
printf '{"_event":"v2_runner_on_ok",%s,"hosts":{"charlie":{"rc":0,"stdout":"echo restarted","stderr":""}}}\n' "$task"
exit 4
`
	FixtureHold   = "hold"
	FixtureScript = `#!/bin/sh
while [ -e "$GOANSIBLE_CAPTURE/hold" ]; do sleep 0.05; done
printf '%s\n' "$@" > "$GOANSIBLE_CAPTURE/arguments"
for a in "$@"; do
	case "$a" in
	*/netbox.yaml) cat "$a" > "$GOANSIBLE_CAPTURE/inventory" ;;
	esac
done
printf '%s' "$ANSIBLE_STDOUT_CALLBACK" > "$GOANSIBLE_CAPTURE/callback"
if [ -e "$GOANSIBLE_CAPTURE/events" ]; then
	cat "$GOANSIBLE_CAPTURE/events"
fi
`
)
