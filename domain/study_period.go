package domain

import "time"

type StudyPeriodUnit string

const (
	StudyPeriodWeek  StudyPeriodUnit = "week"
	StudyPeriodMonth StudyPeriodUnit = "month"
)

type StudyPeriod struct {
	unit  StudyPeriodUnit
	start time.Time
	end   time.Time
}

func NewStudyPeriod(unit StudyPeriodUnit, day time.Time) StudyPeriod {
	day = truncateToDate(day)
	if unit == StudyPeriodMonth {
		start := day.AddDate(0, 0, 1-day.Day())
		return StudyPeriod{unit: unit, start: start, end: start.AddDate(0, 1, -1)}
	}

	start := day.AddDate(0, 0, -daysSinceMonday(day))
	return StudyPeriod{unit: unit, start: start, end: start.AddDate(0, 0, 6)}
}

func (p StudyPeriod) Unit() StudyPeriodUnit {
	return p.unit
}

func (p StudyPeriod) Start() time.Time {
	return p.start
}

func (p StudyPeriod) End() time.Time {
	return p.end
}

func (p StudyPeriod) Days() []time.Time {
	var days []time.Time
	for d := p.start; !d.After(p.end); d = d.AddDate(0, 0, 1) {
		days = append(days, d)
	}

	return days
}

func (p StudyPeriod) Previous() StudyPeriod {
	return NewStudyPeriod(p.unit, p.start.AddDate(0, 0, -1))
}

func (p StudyPeriod) Next() StudyPeriod {
	return NewStudyPeriod(p.unit, p.end.AddDate(0, 0, 1))
}

func (p StudyPeriod) Contains(day time.Time) bool {
	return !day.Before(p.start) && !day.After(p.end)
}

func daysSinceMonday(day time.Time) int {
	return (int(day.Weekday()) + 6) % 7
}
