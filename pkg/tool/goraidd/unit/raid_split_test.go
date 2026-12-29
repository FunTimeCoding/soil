package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/domain/raid_split"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/unit/raid_tester"
	"testing"
)

func TestBreakUnderSameLeaderStaysOneRaid(t *testing.T) {
	o := raid_tester.New()
	o.Fight(5, "alfa", "abcdef")
	o.Pause(74)
	o.Fight(5, "alfa", "abcdef")
	assert.Count(t, 1, raid_split.Split(o.Fights))
}

func TestTwoQuietHoursEndRaid(t *testing.T) {
	o := raid_tester.New()
	o.Fight(5, "alfa", "abcdef")
	o.Pause(125)
	o.Fight(5, "alfa", "abcdef")
	assert.Count(t, 2, raid_split.Split(o.Fights))
}

func TestLeadPassedOnInSameSquadStaysOneRaid(t *testing.T) {
	o := raid_tester.New()
	o.Fight(3, "alfa", "abcdefghij")
	o.Fight(3, "bravo", "abcdefgxyz")
	groups := raid_split.Split(o.Fights)
	assert.Count(t, 1, groups)
	assert.String(t, "Sat 24 Oct, Alfa → Bravo", groups[0].Name())
}

func TestOtherLeaderWithOtherPeopleBeginsRaid(t *testing.T) {
	o := raid_tester.New()
	o.Fight(5, "alfa", "abcdefghij")
	o.Fight(5, "bravo", "abcdestuvw")
	groups := raid_split.Split(o.Fights)
	assert.Count(t, 2, groups)
	assert.String(t, "Sat 24 Oct, Alfa", groups[0].Name())
	assert.String(t, "Sat 24 Oct, Bravo", groups[1].Name())
}

func TestLeaderOnOtherCharacterStaysOneRaid(t *testing.T) {
	o := raid_tester.New()
	o.Fight(2, "alfa", "abcdef")
	o.Character = "Charlie"
	o.Fight(4, "alfa", "stuvwx")
	groups := raid_split.Split(o.Fights)
	assert.Count(t, 1, groups)
	assert.String(t, "Sat 24 Oct, Charlie", groups[0].Name())
}

func TestFightWithoutLeaderDoesNotHideNewSquad(t *testing.T) {
	o := raid_tester.New()
	o.Fight(5, "alfa", "abcdefghij")
	o.Fight(1, "", "abc")
	o.Fight(5, "bravo", "abcstuvwxy")
	assert.Count(t, 2, raid_split.Split(o.Fights))
}

func TestFightWithoutLeaderDoesNotSplitRaid(t *testing.T) {
	o := raid_tester.New()
	o.Fight(3, "alfa", "abcdefghij")
	o.Fight(1, "", "stu")
	o.Fight(3, "alfa", "abcdefghij")
	assert.Count(t, 1, raid_split.Split(o.Fights))
}

func TestFourFightsAreNoRaid(t *testing.T) {
	o := raid_tester.New()
	o.Fight(4, "alfa", "abcdef")
	assert.Count(t, 0, raid_split.Split(o.Fights))
	o.Fight(1, "alfa", "abcdef")
	assert.Count(t, 1, raid_split.Split(o.Fights))
}

func TestRaidWithoutLeaderIsNamedByItsDay(t *testing.T) {
	o := raid_tester.New()
	o.Fight(5, "", "abcdef")
	assert.String(t, "Sat 24 Oct", raid_split.Split(o.Fights)[0].Name())
}
