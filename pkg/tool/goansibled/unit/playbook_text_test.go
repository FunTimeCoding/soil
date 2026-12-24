package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/external/playbook_text"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/unit/ansible_event_tester"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/unit/service_tester"
	"strings"
	"testing"
)

func TestPlaybookTextMatchesAnsibleDefaultWithTimings(t *testing.T) {
	assert.String(
		t,
		`
PLAY [Alfa play] ***************************************************************

TASK [Bravo command] (3.0s) ****************************************************
ok: [alfa]
fatal: [zulu]: UNREACHABLE! => {"changed": false, "msg": "Task failed: Failed to connect to the host via ssh: ssh: connect to host 192.0.2.1 port 22: Operation timed out", "unreachable": true}

TASK [Charlie change] (0.8s) ***************************************************
changed: [alfa]

TASK [Echo skipped] (0.0s) *****************************************************
skipping: [alfa]

TASK [Foxtrot loop] (0.5s) *****************************************************
ok: [alfa] => (item=golf)
ok: [alfa] => (item=hotel)

TASK [India hidden] (0.2s) *****************************************************
ok: [alfa]

TASK [Kilo failure] (0.0s) *****************************************************
fatal: [alfa]: FAILED! => {"changed": false, "msg": "kilo"}

TASK [Lima rescue] (0.0s) ******************************************************
ok: [alfa] => {
    "msg": "lima"
}

TASK [Mike ignored] (0.2s) *****************************************************
fatal: [alfa]: FAILED! => {"changed": false, "changed_when_result": false, "cmd": ["false"], "delta": "0:00:00.002733", "end": "2026-12-01 00:40:35.254186", "msg": "The command exited with a non-zero return code.", "rc": 1, "start": "2026-12-01 00:40:35.251453", "stderr": "", "stderr_lines": [], "stdout": "", "stdout_lines": []}
...ignoring

RUNNING HANDLER [Delta handler] (0.0s) *****************************************
ok: [alfa] => {
    "msg": "delta"
}

PLAY [November play] ***********************************************************

TASK [Oscar failure] (0.0s) ****************************************************
fatal: [alfa]: FAILED! => {"changed": false, "msg": "oscar"}

PLAY RECAP *********************************************************************
alfa                       : ok=7    changed=1    unreachable=0    failed=1    skipped=1    rescued=1    ignored=1
zulu                       : ok=0    changed=0    unreachable=1    failed=0    skipped=0    rescued=0    ignored=0

`,
		playbook_text.Render(ansible_event_tester.New(t).Events()),
	)
}

func TestFoundRunRenderedFromEvents(t *testing.T) {
	o := service_tester.New(
		t,
		nil,
		service_tester.WithEvents(constant.FixtureRunEvents),
	)
	r, e := o.Service().Find(t.Context(), o.AwaitRun().Identifier)
	assert.NoError(t, e)
	assert.True(t, strings.HasPrefix(r.Output, "\nPLAY [Alfa play] *"))
	assert.StringContains(t, "TASK [Bravo command] (3.0s) *", r.Output)
}

func TestFoundRunWithoutEventsKeepsStoredOutput(t *testing.T) {
	o := service_tester.New(t, nil)
	o.Service()
	o.AwaitRun()
	r, e := o.Service().Find(t.Context(), o.LegacyRun("PLAY [bravo] ***"))
	assert.NoError(t, e)
	assert.String(t, "PLAY [bravo] ***", r.Output)
}
