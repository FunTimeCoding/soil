package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/unit/target_tester"
	"testing"
)

func TestMatchGlob(t *testing.T) {
	s := target_tester.New(t)
	assert.Strings(
		t,
		[]string{"web1.host.example", "web2.host.example"},
		s.Matched(constant.MatchGlob, "web*"),
	)
	assert.Strings(
		t,
		[]string{"db1.host.example"},
		s.Matched(constant.MatchGlob, "db[0-9].host.example"),
	)
	assert.Strings(
		t,
		[]string{"web2.host.example"},
		s.Matched(constant.MatchGlob, "web[!1]*"),
	)
	assert.Strings(
		t,
		[]string{"db1.host.example", "db12.host"},
		s.Matched(constant.MatchGlob, "db[^1]*"),
	)
	assert.Strings(t, []string{"db12.host"}, s.Matched("", "*.host"))
	assert.Strings(t, []string{}, s.Matched(constant.MatchGlob, "WEB*"))
}

func TestMatchPcre(t *testing.T) {
	s := target_tester.New(t)
	assert.Strings(
		t,
		[]string{"db1.host.example", "db12.host"},
		s.Matched(constant.MatchPcre, "db1"),
	)
	assert.Strings(t, []string{}, s.Matched(constant.MatchPcre, "host"))
	assert.Strings(
		t,
		[]string{"web2.host.example"},
		s.Matched(constant.MatchPcre, `(?!web1)web\d`),
	)
	assert.Strings(
		t,
		[]string{"db12.host"},
		s.Matched(constant.MatchPcre, `(?!(db1\.|web))(?![a-c])\w+\.host`),
	)
	assert.Strings(
		t,
		[]string{"db1.host.example", "db12.host"},
		s.Matched(constant.MatchPcre, `(?!x\)y)db`),
	)
	assert.Strings(t, []string{}, s.Matched(constant.MatchPcre, "web(?!1)"))
	assert.Strings(
		t,
		[]string{
			"db1.host.example",
			"db12.host",
			"web1.host.example",
			"web2.host.example",
		},
		s.Unknown(constant.MatchPcre, "web(?!1)"),
	)
	assert.Strings(
		t,
		[]string{
			"db1.host.example",
			"db12.host",
			"web1.host.example",
			"web2.host.example",
		},
		s.Unknown(constant.MatchPcre, "(?!web)("),
	)
}

func TestMatchList(t *testing.T) {
	assert.Strings(
		t,
		[]string{"db1.host.example", "web2.host.example"},
		target_tester.New(t).Matched(
			constant.MatchList,
			"web2.host.example,db1.host.example,db12.host.example",
		),
	)
}

func TestMatchGrain(t *testing.T) {
	s := target_tester.New(t)
	assert.Strings(
		t,
		[]string{"db1.host.example", "web1.host.example"},
		s.Matched(constant.MatchGrain, "oscodename:bookworm"),
	)
	assert.Strings(
		t,
		[]string{"db1.host.example", "web1.host.example", "web2.host.example"},
		s.Matched(constant.MatchGrain, "os:debian"),
	)
	assert.Strings(
		t,
		[]string{"db1.host.example"},
		s.Matched(constant.MatchGrain, "roles:database"),
	)
	assert.Strings(
		t,
		[]string{"db1.host.example"},
		s.Matched(constant.MatchGrain, "cluster:name:north"),
	)
	assert.Strings(
		t,
		[]string{},
		s.Matched(constant.MatchGrain, "cluster:north"),
	)
	assert.Strings(
		t,
		[]string{"db1.host.example"},
		s.Matched(constant.MatchGrain, "cluster:name"),
	)
	assert.Strings(
		t,
		[]string{"web1.host.example"},
		s.Matched(constant.MatchGrain, "site.tier:front"),
	)
	assert.Strings(
		t,
		[]string{"db1.host.example"},
		s.Matched(constant.MatchGrain, "cluster:zone[1]"),
	)
	assert.Strings(
		t,
		[]string{"db1.host.example"},
		s.Matched(constant.MatchGrain, "cluster:na*"),
	)
	assert.Strings(t, []string{}, s.Matched(constant.MatchGrain, "os"))
	assert.Strings(t, []string{}, s.Unknown(constant.MatchGrain, "os"))
	assert.Strings(t, []string{}, s.Matched(constant.MatchGrain, "virtual:kvm"))
	assert.Strings(
		t,
		[]string{
			"db1.host.example",
			"db12.host",
			"web1.host.example",
			"web2.host.example",
		},
		s.Unknown(constant.MatchGrain, "virtual:kvm"),
	)
	assert.Strings(
		t,
		[]string{"web2.host.example"},
		s.Matched(constant.MatchGrainPcre, "oscodename:b.*e"),
	)
	assert.Strings(
		t,
		[]string{"web1.host.example"},
		s.Matched(constant.MatchGrainPcre, "roles:(proxy|cache)"),
	)
}

func TestMatchGrainList(t *testing.T) {
	s := target_tester.New(t)
	assert.Strings(
		t,
		[]string{"db1.host.example"},
		s.Matched(constant.MatchGrain, "disks:name:sdb"),
	)
	assert.Strings(
		t,
		[]string{"db1.host.example"},
		s.Matched(constant.MatchGrain, "disks:1:name:sdb"),
	)
	assert.Strings(
		t,
		[]string{"db1.host.example"},
		s.Matched(constant.MatchGrain, "disks:-1:name:sdb"),
	)
	assert.Strings(
		t,
		[]string{},
		s.Matched(constant.MatchGrain, "disks:2:name:sda"),
	)
}

func TestMatchCompound(t *testing.T) {
	s := target_tester.New(t)
	assert.Strings(
		t,
		[]string{"web1.host.example"},
		s.Matched(constant.MatchCompound, "G@oscodename:bookworm and web*"),
	)
	assert.Strings(
		t,
		[]string{
			"db1.host.example",
			"db12.host",
			"web1.host.example",
			"web2.host.example",
		},
		s.Matched(constant.MatchCompound, "web* or E@db1"),
	)
	assert.Strings(
		t,
		[]string{"db12.host"},
		s.Matched(constant.MatchCompound, "not G@os:Debian"),
	)
	assert.Strings(
		t,
		[]string{"db1.host.example", "db12.host", "web2.host.example"},
		s.Matched(
			constant.MatchCompound,
			"( web* or db* ) and not G@roles:proxy",
		),
	)
	assert.Strings(
		t,
		[]string{"db12.host", "web2.host.example"},
		s.Matched(
			constant.MatchCompound,
			"L@web2.host.example,db1.host or P@os:ubu.*u",
		),
	)
	assert.Strings(
		t,
		[]string{"db12.host"},
		s.Matched(constant.MatchCompound, "not ( web* or G@roles:database )"),
	)
	assert.Strings(
		t,
		[]string{"web1.host.example", "web2.host.example"},
		s.Matched(constant.MatchCompound, "web* not G@os:Ubuntu"),
	)
	assert.Strings(
		t,
		[]string{"web2.host.example"},
		s.Matched(constant.MatchCompound, "web* not G@roles:proxy"),
	)
	assert.Strings(
		t,
		[]string{"db1.host.example", "web1.host.example", "web2.host.example"},
		s.Matched(constant.MatchCompound, "G%@os%Debian"),
	)
	assert.Strings(
		t,
		[]string{"db1.host.example"},
		s.Matched(constant.MatchCompound, "G@cluster:name:north"),
	)
	assert.Strings(t, []string{}, s.Matched(constant.MatchCompound, "X@web*"))
	assert.Strings(t, []string{}, s.Unknown(constant.MatchCompound, "X@web*"))
	assert.Strings(
		t,
		[]string{},
		s.Matched(constant.MatchCompound, "g@os:Debian"),
	)
	assert.Strings(
		t,
		[]string{},
		s.Unknown(constant.MatchCompound, "g@os:Debian"),
	)
}

func TestMatchCompoundSplitsOnSpaces(t *testing.T) {
	s := target_tester.New(t)
	assert.Strings(
		t,
		[]string{},
		s.Matched(constant.MatchCompound, "(web* or db*) and not G@roles:proxy"),
	)
	assert.Strings(
		t,
		[]string{"db1.host.example", "db12.host"},
		s.Matched(constant.MatchCompound, "(web* or db*"),
	)
}

func TestMatchCompoundInvalid(t *testing.T) {
	s := target_tester.New(t)

	for _, target := range []string{
		"web* db*",
		"and web*",
		"( web*",
		"web* )",
		"not not db1*",
		"( and web* )",
		"and or web*",
		"web* ) or ( db*",
		"web* or",
		"",
	} {
		assert.Strings(t, []string{}, s.Matched(constant.MatchCompound, target))
		assert.Strings(t, []string{}, s.Unknown(constant.MatchCompound, target))
	}
}

func TestMatchCompoundUnknown(t *testing.T) {
	s := target_tester.New(t)
	assert.Strings(
		t,
		[]string{"db1.host.example", "db12.host"},
		s.Matched(constant.MatchCompound, "db* or I@role:web"),
	)
	assert.Strings(
		t,
		[]string{"web1.host.example", "web2.host.example"},
		s.Unknown(constant.MatchCompound, "db* or I@role:web"),
	)
	assert.Strings(
		t,
		[]string{},
		s.Matched(constant.MatchCompound, "web* and I@role:web"),
	)
	assert.Strings(
		t,
		[]string{"web1.host.example", "web2.host.example"},
		s.Unknown(constant.MatchCompound, "web* and I@role:web"),
	)
	assert.Strings(
		t,
		[]string{"web1.host.example", "web2.host.example"},
		s.Unknown(constant.MatchCompound, "not ( db* or I@role:web )"),
	)
	assert.Strings(t, []string{}, s.Matched("unknown", "web*"))
	assert.Strings(
		t,
		[]string{
			"db1.host.example",
			"db12.host",
			"web1.host.example",
			"web2.host.example",
		},
		s.Unknown("unknown", "web*"),
	)
}
