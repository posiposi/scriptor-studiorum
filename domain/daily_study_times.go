package domain

import "time"

type DailyStudyTimes []DailyStudyTime

func NewDailyStudyTimes(period StudyPeriod, recorded []DailyStudyTime) DailyStudyTimes {
	minutes := make(map[time.Time]int, len(recorded))
	for _, r := range recorded {
		minutes[truncateToDate(r.Date)] += r.Minutes
	}

	days := period.Days()
	times := make(DailyStudyTimes, 0, len(days))
	for _, d := range days {
		times = append(times, DailyStudyTime{Date: d, Minutes: minutes[d]})
	}

	return times
}

func (t DailyStudyTimes) TotalMinutes() int {
	total := 0
	for _, d := range t {
		total += d.Minutes
	}

	return total
}

func (t DailyStudyTimes) ByWeek() []WeeklyStudyTime {
	var weeks []WeeklyStudyTime
	for i, d := range t {
		if i == 0 || d.Date.Weekday() == time.Monday {
			weeks = append(weeks, WeeklyStudyTime{Start: d.Date})
		}
		last := &weeks[len(weeks)-1]
		last.End = d.Date
		last.Minutes += d.Minutes
	}

	return weeks
}
