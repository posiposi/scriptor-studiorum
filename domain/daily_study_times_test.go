package domain_test

import (
	"reflect"
	"testing"
	"time"

	"app/domain"
)

func TestNewDailyStudyTimes(t *testing.T) {
	period := domain.NewStudyPeriod(domain.StudyPeriodWeek, day(2026, 12, 21))
	allZero := domain.DailyStudyTimes{
		{Date: day(2026, 12, 21)}, {Date: day(2026, 12, 22)}, {Date: day(2026, 12, 23)}, {Date: day(2026, 12, 24)},
		{Date: day(2026, 12, 25)}, {Date: day(2026, 12, 26)}, {Date: day(2026, 12, 27)},
	}
	filled := domain.DailyStudyTimes{
		{Date: day(2026, 12, 21)}, {Date: day(2026, 12, 22), Minutes: 90}, {Date: day(2026, 12, 23)}, {Date: day(2026, 12, 24)},
		{Date: day(2026, 12, 25)}, {Date: day(2026, 12, 26)}, {Date: day(2026, 12, 27), Minutes: 30},
	}

	testCases := []struct {
		name     string
		recorded []domain.DailyStudyTime
		want     domain.DailyStudyTimes
	}{
		{
			name:     "記録がない日は0分で埋める",
			recorded: []domain.DailyStudyTime{{Date: day(2026, 12, 22), Minutes: 90}, {Date: day(2026, 12, 27), Minutes: 30}},
			want:     filled,
		},
		{
			name:     "日付順に並べる",
			recorded: []domain.DailyStudyTime{{Date: day(2026, 12, 27), Minutes: 30}, {Date: day(2026, 12, 22), Minutes: 90}},
			want:     filled,
		},
		{name: "記録がない", recorded: []domain.DailyStudyTime{}, want: allZero},
		{name: "nil", recorded: nil, want: allZero},
		{
			name: "期間外の日は含めない",
			recorded: []domain.DailyStudyTime{
				{Date: day(2026, 12, 20), Minutes: 50}, {Date: day(2026, 12, 22), Minutes: 90}, {Date: day(2026, 12, 28), Minutes: 40},
			},
			want: domain.DailyStudyTimes{
				{Date: day(2026, 12, 21)}, {Date: day(2026, 12, 22), Minutes: 90}, {Date: day(2026, 12, 23)}, {Date: day(2026, 12, 24)},
				{Date: day(2026, 12, 25)}, {Date: day(2026, 12, 26)}, {Date: day(2026, 12, 27)},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := domain.NewDailyStudyTimes(period, tc.recorded)

			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("NewDailyStudyTimes() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestDailyStudyTimesTotalMinutes(t *testing.T) {
	testCases := []struct {
		name  string
		times domain.DailyStudyTimes
		want  int
	}{
		{
			name:  "合計する",
			times: domain.DailyStudyTimes{{Date: day(2026, 12, 21), Minutes: 90}, {Date: day(2026, 12, 22)}, {Date: day(2026, 12, 23), Minutes: 30}},
			want:  120,
		},
		{name: "空", times: domain.DailyStudyTimes{}, want: 0},
		{name: "nil", times: nil, want: 0},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.times.TotalMinutes(); got != tc.want {
				t.Errorf("TotalMinutes() = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestDailyStudyTimesByWeek(t *testing.T) {
	month := func(year int, m time.Month) domain.StudyPeriod {
		return domain.NewStudyPeriod(domain.StudyPeriodMonth, day(year, m, 1))
	}
	week := func(start, end time.Time, minutes int) domain.WeeklyStudyTime {
		return domain.WeeklyStudyTime{Start: start, End: end, Minutes: minutes}
	}

	testCases := []struct {
		name  string
		times domain.DailyStudyTimes
		want  []domain.WeeklyStudyTime
	}{
		{
			name: "月曜始まりの月は4区間",
			times: domain.NewDailyStudyTimes(month(2027, 2), []domain.DailyStudyTime{
				{Date: day(2027, 2, 1), Minutes: 10}, {Date: day(2027, 2, 28), Minutes: 20},
			}),
			want: []domain.WeeklyStudyTime{
				week(day(2027, 2, 1), day(2027, 2, 7), 10),
				week(day(2027, 2, 8), day(2027, 2, 14), 0),
				week(day(2027, 2, 15), day(2027, 2, 21), 0),
				week(day(2027, 2, 22), day(2027, 2, 28), 20),
			},
		},
		{
			name: "火曜始まりの月は月初で切る",
			times: domain.NewDailyStudyTimes(month(2026, 12), []domain.DailyStudyTime{
				{Date: day(2026, 12, 1), Minutes: 60}, {Date: day(2026, 12, 6), Minutes: 30},
				{Date: day(2026, 12, 7), Minutes: 45}, {Date: day(2026, 12, 31), Minutes: 20},
			}),
			want: []domain.WeeklyStudyTime{
				week(day(2026, 12, 1), day(2026, 12, 6), 90),
				week(day(2026, 12, 7), day(2026, 12, 13), 45),
				week(day(2026, 12, 14), day(2026, 12, 20), 0),
				week(day(2026, 12, 21), day(2026, 12, 27), 0),
				week(day(2026, 12, 28), day(2026, 12, 31), 20),
			},
		},
		{
			name: "日曜始まりの月は最初が1日だけ",
			times: domain.NewDailyStudyTimes(month(2026, 11), []domain.DailyStudyTime{
				{Date: day(2026, 11, 1), Minutes: 15}, {Date: day(2026, 11, 30), Minutes: 25},
			}),
			want: []domain.WeeklyStudyTime{
				week(day(2026, 11, 1), day(2026, 11, 1), 15),
				week(day(2026, 11, 2), day(2026, 11, 8), 0),
				week(day(2026, 11, 9), day(2026, 11, 15), 0),
				week(day(2026, 11, 16), day(2026, 11, 22), 0),
				week(day(2026, 11, 23), day(2026, 11, 29), 0),
				week(day(2026, 11, 30), day(2026, 11, 30), 25),
			},
		},
		{
			name: "月曜で終わる月は最後が1日だけ",
			times: domain.NewDailyStudyTimes(month(2026, 8), []domain.DailyStudyTime{
				{Date: day(2026, 8, 31), Minutes: 40},
			}),
			want: []domain.WeeklyStudyTime{
				week(day(2026, 8, 1), day(2026, 8, 2), 0),
				week(day(2026, 8, 3), day(2026, 8, 9), 0),
				week(day(2026, 8, 10), day(2026, 8, 16), 0),
				week(day(2026, 8, 17), day(2026, 8, 23), 0),
				week(day(2026, 8, 24), day(2026, 8, 30), 0),
				week(day(2026, 8, 31), day(2026, 8, 31), 40),
			},
		},
		{
			name:  "記録がない月はすべて0分の区間",
			times: domain.NewDailyStudyTimes(month(2026, 12), []domain.DailyStudyTime{}),
			want: []domain.WeeklyStudyTime{
				week(day(2026, 12, 1), day(2026, 12, 6), 0),
				week(day(2026, 12, 7), day(2026, 12, 13), 0),
				week(day(2026, 12, 14), day(2026, 12, 20), 0),
				week(day(2026, 12, 21), day(2026, 12, 27), 0),
				week(day(2026, 12, 28), day(2026, 12, 31), 0),
			},
		},
		{name: "空なら区間を返さない", times: domain.DailyStudyTimes{}, want: nil},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.times.ByWeek()

			if len(tc.want) == 0 {
				if len(got) != 0 {
					t.Errorf("ByWeek() = %v, want empty", got)
				}
				return
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("ByWeek() = %v, want %v", got, tc.want)
			}
			sum := 0
			for _, w := range got {
				sum += w.Minutes
			}
			if sum != tc.times.TotalMinutes() {
				t.Errorf("sum of ByWeek() minutes = %d, want TotalMinutes() %d", sum, tc.times.TotalMinutes())
			}
		})
	}
}
