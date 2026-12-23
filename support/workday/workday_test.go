package workday_test

import (
	"testing"
	"time"

	"app/support/workday"
)

func TestMinutesOfDay(t *testing.T) {
	cases := map[string]int{"00:00": 0, "09:30": 570, "09:30:00": 570, "23:59": 1439}
	for clock, want := range cases {
		got, ok := workday.MinutesOfDay(clock)
		if !ok || got != want {
			t.Errorf("%s: got %d (%v), want %d", clock, got, ok, want)
		}
	}

	for _, clock := range []string{"", "9", "24:00", "09:60", "ab:cd"} {
		if _, ok := workday.MinutesOfDay(clock); ok {
			t.Errorf("%q should not parse", clock)
		}
	}
}

func TestWeekdayUsesISONumbers(t *testing.T) {
	if workday.Weekday(time.Monday) != 1 || workday.Weekday(time.Sunday) != 7 {
		t.Fatal("Monday should be 1 and Sunday 7")
	}
}

func TestLateAndEarlyLeave(t *testing.T) {
	shift := workday.Shift{Start: "09:00", End: "17:00", LateTolerance: 10, EarlyTolerance: 5}

	if shift.Late(9*60+10) != 0 || shift.Late(9*60+11) != 11 {
		t.Fatal("lateness is counted from the start once the tolerance is exceeded")
	}

	if shift.EarlyLeave(17*60-5) != 0 || shift.EarlyLeave(16*60) != 60 {
		t.Fatal("early leave is counted from the end once the tolerance is exceeded")
	}
}

func TestOvernightShifts(t *testing.T) {
	shift := workday.Shift{Start: "22:00", End: "06:00", CrossesMidnight: true}

	if got := shift.EarlyLeave(5*60 + workday.MinutesPerDay); got != 60 {
		t.Fatalf("leaving at 05:00 the next day is 60 minutes early, got %d", got)
	}
}

func TestFlexibleShiftsAreNeverLate(t *testing.T) {
	shift := workday.Shift{Start: "09:00", End: "17:00", Flexible: true}

	if shift.Late(15*60) != 0 || shift.EarlyLeave(10*60) != 0 {
		t.Fatal("flexible shifts have no lateness or early leave")
	}
}
