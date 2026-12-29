package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/unit/service_tester"
	"testing"
	"time"
)

func TestRaidGrowsAndFinishesAfterQuietHours(t *testing.T) {
	evening := time.Now().Add(-time.Hour).Truncate(time.Second)
	now := evening
	o := service_tester.New(
		t,
		service_tester.WithClock(func() time.Time { return now }),
	)

	for i := range 4 {
		o.SquadFight(evening.Add(time.Duration(i)*time.Minute*3), "a", "abcdef")
	}

	assert.Count(t, 0, o.Raids())
	o.SquadFight(evening.Add(12*time.Minute), "a", "abcdef")
	now = evening.Add(14 * time.Minute)
	first := o.Raids()
	assert.Count(t, 1, first)
	assert.Integer(t, 5, first[0].Fights)
	assert.True(t, first[0].Running)
	assert.True(t, first[0].Identifier > 0)
	attendance, e := o.Service().PlayerAttendance(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 0, attendance)
	o.SquadFight(evening.Add(30*time.Minute), "a", "abcdef")
	now = evening.Add(130 * time.Minute)
	grown := o.Raids()
	assert.Count(t, 1, grown)
	assert.Integer(t, 6, grown[0].Fights)
	assert.True(t, grown[0].Running)
	assert.True(t, grown[0].Identifier == first[0].Identifier)
	now = evening.Add(152 * time.Minute)
	finished := o.Raids()
	assert.Count(t, 1, finished)
	assert.False(t, finished[0].Running)
	attendance, e = o.Service().PlayerAttendance(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 6, attendance)
	assert.Integer(t, 1, attendance[0].Available)
	assert.Integer(t, 1, attendance[0].Fights)
	assert.String(t, "a", attendance[0].Characters)
}

func TestNextRaidFinishesEarlierOne(t *testing.T) {
	evening := time.Now().Add(-time.Hour).Truncate(time.Second)
	o := service_tester.New(t)

	for i := range 5 {
		o.SquadFight(evening.Add(time.Duration(i)*time.Minute*3), "a", "abcdef")
		o.SquadFight(
			evening.Add(time.Duration(20+i*3)*time.Minute),
			"u",
			"uvwxyz",
		)
	}

	raids := o.Raids()
	assert.Count(t, 2, raids)
	assert.True(t, raids[0].Running)
	assert.False(t, raids[1].Running)
}

func TestSmallFightBetweenRealOnesBelongsToRaid(t *testing.T) {
	evening := time.Date(2026, 10, 24, 20, 0, 0, 0, time.Local)
	o := service_tester.New(t)
	o.SquadFight(evening.Add(-10*time.Minute), "", "")

	for i := range 5 {
		o.SquadFight(evening.Add(time.Duration(i)*time.Minute*3), "a", "abcdef")
	}

	o.SquadFight(evening.Add(5*time.Minute), "", "")
	raids := o.Raids()
	assert.Count(t, 1, raids)
	assert.Integer(t, 6, raids[0].Fights)
}

func TestLateFightJoinsItsRaid(t *testing.T) {
	evening := time.Date(2026, 10, 24, 20, 0, 0, 0, time.Local)
	o := service_tester.New(t)

	for i := range 5 {
		o.SquadFight(evening.Add(time.Duration(i)*time.Hour), "a", "abcdef")
	}

	before := o.Raids()
	o.SquadFight(evening.Add(-time.Hour), "a", "abcdef")
	after := o.Raids()
	assert.Count(t, 1, after)
	assert.Integer(t, 6, after[0].Fights)
	assert.True(t, before[0].Identifier == after[0].Identifier)
	assert.True(t, after[0].Date.Equal(evening.Add(-time.Hour)))
}

func TestRaidMadeByHandStaysAsItIs(t *testing.T) {
	evening := time.Date(2026, 10, 24, 20, 0, 0, 0, time.Local)
	o := service_tester.New(t)
	var chosen []string

	for i := range 6 {
		name := o.SquadFight(
			evening.Add(time.Duration(i)*time.Minute*3),
			"a",
			"abcdef",
		)

		if i < 3 {
			chosen = append(chosen, name)
		}
	}

	assert.Count(t, 1, o.Raids())
	made, e := o.Service().CreateRaid(t.Context(), chosen)
	assert.NoError(t, e)
	raids := o.Raids()
	assert.Count(t, 1, raids)
	assert.True(t, raids[0].Identifier == made)
	assert.Integer(t, 3, raids[0].Fights)
	assert.String(t, "Raid 2026-10-24", raids[0].Name)
}

func TestFightsBeforeFirstDayMakeNoRaid(t *testing.T) {
	evening := time.Date(2026, 10, 24, 20, 0, 0, 0, time.Local)
	o := service_tester.New(t)
	o.FirstRaidDay = evening.AddDate(0, 0, 1)

	for i := range 5 {
		o.SquadFight(evening.Add(time.Duration(i)*time.Minute*3), "a", "abcdef")
	}

	assert.Count(t, 0, o.Raids())
}

func TestWithoutFirstRaidDayNoRaidIsMade(t *testing.T) {
	evening := time.Date(2026, 10, 24, 20, 0, 0, 0, time.Local)
	o := service_tester.New(t)
	o.FirstRaidDay = time.Time{}

	for i := range 5 {
		o.SquadFight(evening.Add(time.Duration(i)*time.Minute*3), "a", "abcdef")
	}

	assert.Count(t, 0, o.Raids())
}

func TestEnrichedFightWakesGrouping(t *testing.T) {
	o := service_tester.New(t)
	s := o.Service()
	service_tester.WriteLogCache(o.LogCache, "20261024-201500.zevtc")
	assert.Count(t, 0, s.SyncLogCache(t.Context()))
	assert.Count(t, 0, s.EnrichFights(t.Context()))
	assert.Count(t, 0, s.EnrichmentSignal())
	o.WriteReport("20261024-201500", time.Now())
	assert.Count(t, 0, s.EnrichFights(t.Context()))
	assert.Count(t, 1, s.EnrichmentSignal())
}
