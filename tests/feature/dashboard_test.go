package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type dayMinutes struct {
	day     date.Date
	minutes int
}

type wantWeek struct {
	start, end string
	minutes    int
}

func on(month time.Month, day, minutes int) dayMinutes {
	return dayMinutes{day: date.Date{Year: 2026, Month: month, Day: day}, minutes: minutes}
}

func dateAndMinutes(want dayMinutes) func(*models.StudyRecord) {
	return func(r *models.StudyRecord) {
		r.StudiedOn = want.day
		r.DurationMinutes = want.minutes
	}
}

func decemberWeeks(minutes ...int) []wantWeek {
	return []wantWeek{
		{"2026-12-01", "2026-12-06", minutes[0]},
		{"2026-12-07", "2026-12-13", minutes[1]},
		{"2026-12-14", "2026-12-20", minutes[2]},
		{"2026-12-21", "2026-12-27", minutes[3]},
		{"2026-12-28", "2026-12-31", minutes[4]},
	}
}

func novemberWeeks(minutes ...int) []wantWeek {
	return []wantWeek{
		{"2026-11-01", "2026-11-01", minutes[0]},
		{"2026-11-02", "2026-11-08", minutes[1]},
		{"2026-11-09", "2026-11-15", minutes[2]},
		{"2026-11-16", "2026-11-22", minutes[3]},
		{"2026-11-23", "2026-11-29", minutes[4]},
		{"2026-11-30", "2026-11-30", minutes[5]},
	}
}

type studyTimeCase struct {
	now          time.Time
	url          string
	own          []dayMinutes
	others       []dayMinutes
	wantPeriod   string
	wantStart    string
	wantEnd      string
	wantPrevious string
	wantNext     *string
	wantTotal    int
	wantDays     []int
	wantWeeks    []wantWeek
}

func next(s string) *string {
	return &s
}

func assertStudyTime(t *testing.T, tc studyTimeCase) {
	t.Helper()

	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	category := client.Create(factories.Category.For("user", user))
	otherCategory := client.Create(factories.Category.For("user", other))
	for _, r := range tc.own {
		client.Create(factories.StudyRecord.For("user", user).For("category", category), dateAndMinutes(r))
	}
	for _, r := range tc.others {
		client.Create(factories.StudyRecord.For("user", other).For("category", otherCategory), dateAndMinutes(r))
	}
	now := tc.now
	if now.IsZero() {
		now = japanMidnight
	}

	client.TravelTo(now).ActingAs(&user).Get(tc.url).
		AssertOK().
		AssertInertia("Dashboard").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Equals("studyTime.period", tc.wantPeriod).
				Equals("studyTime.start", tc.wantStart).
				Equals("studyTime.end", tc.wantEnd).
				Equals("studyTime.previous", tc.wantPrevious).
				Equals("studyTime.total_minutes", tc.wantTotal)
			if tc.wantNext == nil {
				props.Equals("studyTime.next", nil)
			} else {
				props.Equals("studyTime.next", *tc.wantNext)
			}

			if tc.wantPeriod == "week" {
				start, err := time.Parse(time.DateOnly, tc.wantStart)
				if err != nil {
					t.Fatal(err)
				}
				props.Count("studyTime.days", len(tc.wantDays)).Missing("studyTime.weeks")
				for i, minutes := range tc.wantDays {
					props.Equals(fmt.Sprintf("studyTime.days.%d.date", i), start.AddDate(0, 0, i).Format(time.DateOnly)).
						Equals(fmt.Sprintf("studyTime.days.%d.minutes", i), minutes)
				}
				return
			}

			props.Count("studyTime.weeks", len(tc.wantWeeks)).Missing("studyTime.days")
			for i, w := range tc.wantWeeks {
				props.Equals(fmt.Sprintf("studyTime.weeks.%d.start", i), w.start).
					Equals(fmt.Sprintf("studyTime.weeks.%d.end", i), w.end).
					Equals(fmt.Sprintf("studyTime.weeks.%d.minutes", i), w.minutes)
			}
		})
}

func TestDashboardShowWeeklyStudyTime(t *testing.T) {
	testCases := []struct {
		name string
		studyTimeCase
	}{
		{
			name: "今週の各日の学習時間を返し記録がない日は0分にする",
			studyTimeCase: studyTimeCase{
				url: "/", own: []dayMinutes{on(12, 21, 60), on(12, 23, 45)},
				wantStart: "2026-12-21", wantEnd: "2026-12-27", wantPrevious: "2026-12-14",
				wantTotal: 105, wantDays: []int{60, 0, 45, 0, 0, 0, 0},
			},
		},
		{
			name: "同じ日の複数の記録を合計する",
			studyTimeCase: studyTimeCase{
				url: "/", own: []dayMinutes{on(12, 22, 30), on(12, 22, 15), on(12, 22, 90)},
				wantStart: "2026-12-21", wantEnd: "2026-12-27", wantPrevious: "2026-12-14",
				wantTotal: 135, wantDays: []int{0, 135, 0, 0, 0, 0, 0},
			},
		},
		{
			name: "他の利用者の記録は含めない",
			studyTimeCase: studyTimeCase{
				url: "/", own: []dayMinutes{on(12, 21, 60)}, others: []dayMinutes{on(12, 21, 100), on(12, 22, 30)},
				wantStart: "2026-12-21", wantEnd: "2026-12-27", wantPrevious: "2026-12-14",
				wantTotal: 60, wantDays: []int{60, 0, 0, 0, 0, 0, 0},
			},
		},
		{
			name: "期間外の記録は含めない",
			studyTimeCase: studyTimeCase{
				url: "/", own: []dayMinutes{on(12, 20, 50), on(12, 21, 10), on(12, 28, 40)},
				wantStart: "2026-12-21", wantEnd: "2026-12-27", wantPrevious: "2026-12-14",
				wantTotal: 10, wantDays: []int{10, 0, 0, 0, 0, 0, 0},
			},
		},
		{
			name: "過去の週を表示する",
			studyTimeCase: studyTimeCase{
				url: "/?period=week&date=2026-12-10", own: []dayMinutes{on(12, 7, 30), on(12, 13, 20)},
				wantStart: "2026-12-07", wantEnd: "2026-12-13", wantPrevious: "2026-11-30", wantNext: next("2026-12-14"),
				wantTotal: 50, wantDays: []int{30, 0, 0, 0, 0, 0, 20},
			},
		},
		{
			name: "未来の日付は今週を表示する",
			studyTimeCase: studyTimeCase{
				url:       "/?period=week&date=2027-01-05",
				wantStart: "2026-12-21", wantEnd: "2026-12-27", wantPrevious: "2026-12-14",
				wantDays: []int{0, 0, 0, 0, 0, 0, 0},
			},
		},
		{
			name: "記録がない",
			studyTimeCase: studyTimeCase{
				url: "/", others: []dayMinutes{on(12, 21, 100)},
				wantStart: "2026-12-21", wantEnd: "2026-12-27", wantPrevious: "2026-12-14",
				wantDays: []int{0, 0, 0, 0, 0, 0, 0},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tc.wantPeriod = "week"
			assertStudyTime(t, tc.studyTimeCase)
		})
	}
}

func TestDashboardShowMonthlyStudyTime(t *testing.T) {
	testCases := []struct {
		name string
		studyTimeCase
	}{
		{
			name: "今月の週ごとの学習時間を返し前月末の記録は最初の棒に入れない",
			studyTimeCase: studyTimeCase{
				url: "/?period=month", own: []dayMinutes{on(11, 30, 100), on(12, 1, 60), on(12, 6, 30), on(12, 7, 45), on(12, 22, 20)},
				wantStart: "2026-12-01", wantEnd: "2026-12-31", wantPrevious: "2026-11-01",
				wantTotal: 155, wantWeeks: decemberWeeks(90, 45, 0, 20, 0),
			},
		},
		{
			name: "過去の月を表示する",
			studyTimeCase: studyTimeCase{
				url: "/?period=month&date=2026-11-15", own: []dayMinutes{on(11, 1, 15), on(11, 30, 100), on(12, 1, 60)},
				wantStart: "2026-11-01", wantEnd: "2026-11-30", wantPrevious: "2026-10-01", wantNext: next("2026-12-01"),
				wantTotal: 115, wantWeeks: novemberWeeks(15, 0, 0, 0, 0, 100),
			},
		},
		{
			name: "未来の日付は今月を表示する",
			studyTimeCase: studyTimeCase{
				url:       "/?period=month&date=2027-01-10",
				wantStart: "2026-12-01", wantEnd: "2026-12-31", wantPrevious: "2026-11-01",
				wantWeeks: decemberWeeks(0, 0, 0, 0, 0),
			},
		},
		{
			name: "他の利用者の記録は含めない",
			studyTimeCase: studyTimeCase{
				url: "/?period=month", own: []dayMinutes{on(12, 1, 60)}, others: []dayMinutes{on(12, 1, 100)},
				wantStart: "2026-12-01", wantEnd: "2026-12-31", wantPrevious: "2026-11-01",
				wantTotal: 60, wantWeeks: decemberWeeks(60, 0, 0, 0, 0),
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tc.wantPeriod = "month"
			assertStudyTime(t, tc.studyTimeCase)
		})
	}
}

func TestDashboardShowInvalidQuery(t *testing.T) {
	weekDays := []int{0, 0, 0, 0, 0, 0, 0}

	testCases := []struct {
		name string
		studyTimeCase
	}{
		{
			name: "不正な period は週間",
			studyTimeCase: studyTimeCase{
				url: "/?period=year", wantPeriod: "week",
				wantStart: "2026-12-21", wantEnd: "2026-12-27", wantPrevious: "2026-12-14", wantDays: weekDays,
			},
		},
		{
			name: "空の period は週間",
			studyTimeCase: studyTimeCase{
				url: "/?period=", wantPeriod: "week",
				wantStart: "2026-12-21", wantEnd: "2026-12-27", wantPrevious: "2026-12-14", wantDays: weekDays,
			},
		},
		{
			name: "日付でない date は今日",
			studyTimeCase: studyTimeCase{
				url: "/?date=abc", wantPeriod: "week",
				wantStart: "2026-12-21", wantEnd: "2026-12-27", wantPrevious: "2026-12-14", wantDays: weekDays,
			},
		},
		{
			name: "存在しない日付は今日",
			studyTimeCase: studyTimeCase{
				url: "/?date=2026-13-01", wantPeriod: "week",
				wantStart: "2026-12-21", wantEnd: "2026-12-27", wantPrevious: "2026-12-14", wantDays: weekDays,
			},
		},
		{
			name: "月間で不正な date は今月",
			studyTimeCase: studyTimeCase{
				url: "/?period=month&date=abc", wantPeriod: "month",
				wantStart: "2026-12-01", wantEnd: "2026-12-31", wantPrevious: "2026-11-01", wantWeeks: decemberWeeks(0, 0, 0, 0, 0),
			},
		},
		{
			name: "不正な period でも正しい date は使う",
			studyTimeCase: studyTimeCase{
				url: "/?period=year&date=2026-11-10", wantPeriod: "week",
				wantStart: "2026-11-09", wantEnd: "2026-11-15", wantPrevious: "2026-11-02", wantNext: next("2026-11-16"), wantDays: weekDays,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assertStudyTime(t, tc.studyTimeCase)
		})
	}
}

func TestDashboardShowJapanDateBoundary(t *testing.T) {
	testCases := []struct {
		name string
		studyTimeCase
	}{
		{
			name: "日本時間で週が変わる直前",
			studyTimeCase: studyTimeCase{
				now: time.Date(2026, 12, 20, 14, 59, 59, 0, time.UTC), url: "/", own: []dayMinutes{on(12, 20, 30)},
				wantPeriod: "week", wantStart: "2026-12-14", wantEnd: "2026-12-20", wantPrevious: "2026-12-07",
				wantTotal: 30, wantDays: []int{0, 0, 0, 0, 0, 0, 30},
			},
		},
		{
			name: "日本時間で週が変わった直後",
			studyTimeCase: studyTimeCase{
				now: time.Date(2026, 12, 20, 15, 0, 0, 0, time.UTC), url: "/", own: []dayMinutes{on(12, 21, 30)},
				wantPeriod: "week", wantStart: "2026-12-21", wantEnd: "2026-12-27", wantPrevious: "2026-12-14",
				wantTotal: 30, wantDays: []int{30, 0, 0, 0, 0, 0, 0},
			},
		},
		{
			name: "日本時間で月が変わる直前",
			studyTimeCase: studyTimeCase{
				now: time.Date(2026, 11, 30, 14, 59, 59, 0, time.UTC), url: "/?period=month", own: []dayMinutes{on(11, 30, 30)},
				wantPeriod: "month", wantStart: "2026-11-01", wantEnd: "2026-11-30", wantPrevious: "2026-10-01",
				wantTotal: 30, wantWeeks: novemberWeeks(0, 0, 0, 0, 0, 30),
			},
		},
		{
			name: "日本時間で月が変わった直後",
			studyTimeCase: studyTimeCase{
				now: time.Date(2026, 11, 30, 15, 0, 0, 0, time.UTC), url: "/?period=month", own: []dayMinutes{on(12, 1, 30)},
				wantPeriod: "month", wantStart: "2026-12-01", wantEnd: "2026-12-31", wantPrevious: "2026-11-01",
				wantTotal: 30, wantWeeks: decemberWeeks(30, 0, 0, 0, 0),
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assertStudyTime(t, tc.studyTimeCase)
		})
	}
}
