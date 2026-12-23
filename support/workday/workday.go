package workday

import (
	"strconv"
	"strings"
	"time"
)

const MinutesPerDay = 24 * 60

func MinutesOfDay(clock string) (int, bool) {
	parts := strings.Split(clock, ":")
	if len(parts) < 2 {
		return 0, false
	}

	hours, err := strconv.Atoi(parts[0])
	if err != nil || hours < 0 || hours > 23 {
		return 0, false
	}

	minutes, err := strconv.Atoi(parts[1])
	if err != nil || minutes < 0 || minutes > 59 {
		return 0, false
	}

	return hours*60 + minutes, true
}

func Weekday(day time.Weekday) int {
	if day == time.Sunday {
		return 7
	}

	return int(day)
}

type Shift struct {
	Start           string
	End             string
	CrossesMidnight bool
	Flexible        bool
	LateTolerance   int
	EarlyTolerance  int
}

func (s Shift) Late(minutesIntoDay int) int {
	start, ok := MinutesOfDay(s.Start)
	if !ok || s.Flexible {
		return 0
	}

	late := minutesIntoDay - start
	if late <= s.LateTolerance {
		return 0
	}

	return late
}

func (s Shift) EarlyLeave(minutesIntoDay int) int {
	end, ok := MinutesOfDay(s.End)
	if !ok || s.Flexible {
		return 0
	}

	if s.CrossesMidnight {
		end += MinutesPerDay
	}

	early := end - minutesIntoDay
	if early <= s.EarlyTolerance {
		return 0
	}

	return early
}
